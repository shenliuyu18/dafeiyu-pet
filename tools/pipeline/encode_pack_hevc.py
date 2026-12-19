#!/usr/bin/env python3
"""把完整形象包 zip（VP9 alpha WebM）转成 macOS 用的 HEVC-with-Alpha 包。

用法（仅 macOS，需 ffmpeg 与已编译的 hevc_alpha_encoder.swift）：
    python3 tools/pipeline/encode_pack_hevc.py \
        --input kimi-full.zip --output kimi-mac.zip \
        --encoder /tmp/hevc-alpha-encoder [--ffmpeg ffmpeg] [--jobs 4]

- 只处理 manifest.json 里的 .webm 动作，动作文件改名为同名 .mov；其余文件原样复制。
- 图集包（如 gptv1，无 .webm）直接跳过、不产出 zip。
- 编码参数与内置动画对齐：640×360，video/alpha quality 0.50，GOP 2 秒。
"""

import argparse
import hashlib
import io
import json
import os
import subprocess
import sys
import tempfile
import zipfile
from concurrent.futures import ThreadPoolExecutor, as_completed

for _s in (sys.stdout, sys.stderr):
    try:
        _s.reconfigure(encoding="utf-8", errors="replace")
    except Exception:
        pass

STORE_EXT = (".webm", ".webp", ".mp4", ".png", ".jpg", ".jpeg", ".mov")


def sha256_file(path):
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def find_manifest(zf):
    hits = []
    for name in zf.namelist():
        clean = name.lstrip("./")
        if clean == "manifest.json":
            hits.append("")
        elif clean.endswith("/manifest.json") and clean.count("/") == 1:
            hits.append(clean[: -len("manifest.json")])
    if not hits:
        raise SystemExit("zip 内没有 manifest.json")
    if len(hits) > 1:
        raise SystemExit("zip 内有多份 manifest.json，无法确定使用哪一份")
    return hits[0]


def encode_one(job, ffmpeg, encoder, width, height, vq, aq, gop):
    idx, webm_path, mov_path, fps = job
    dec_cmd = [
        ffmpeg, "-hide_banner", "-loglevel", "error",
        "-c:v", "libvpx-vp9", "-i", webm_path,
        "-an", "-f", "rawvideo", "-pix_fmt", "bgra", "pipe:1",
    ]
    enc_cmd = [
        encoder, mov_path, str(width), str(height), str(fps),
        f"{vq:.2f}", f"{aq:.2f}", str(gop), "0",
    ]
    dec = subprocess.Popen(dec_cmd, stdout=subprocess.PIPE, stderr=subprocess.PIPE)
    enc = subprocess.Popen(enc_cmd, stdin=dec.stdout, stdout=subprocess.DEVNULL, stderr=subprocess.PIPE)
    dec.stdout.close()
    _, enc_err = enc.communicate()
    dec.wait()
    dec_err = dec.stderr.read()
    dec.stderr.close()
    if dec.returncode != 0 or enc.returncode != 0 or not os.path.isfile(mov_path) or os.path.getsize(mov_path) == 0:
        raise RuntimeError(
            f"转码失败 [{os.path.basename(webm_path)}]: ffmpeg rc={dec.returncode} "
            f"{dec_err.decode('utf-8', 'replace')[-300:]} encoder rc={enc.returncode} "
            f"{enc_err.decode('utf-8', 'replace')[-300:]}"
        )
    return idx, os.path.getsize(mov_path)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--input", required=True, help="完整版形象包 zip")
    ap.add_argument("--output", required=True, help="输出的 macOS HEVC 包 zip")
    ap.add_argument("--encoder", required=True, help="hevc-alpha-encoder 可执行文件")
    ap.add_argument("--ffmpeg", default="ffmpeg")
    ap.add_argument("--jobs", type=int, default=4)
    ap.add_argument("--width", type=int, default=640)
    ap.add_argument("--height", type=int, default=360)
    ap.add_argument("--video-quality", type=float, default=0.50)
    ap.add_argument("--alpha-quality", type=float, default=0.50)
    ap.add_argument("--keyframe-seconds", type=float, default=2.0)
    args = ap.parse_args()

    with zipfile.ZipFile(args.input) as zin:
        prefix = find_manifest(zin)
        manifest = json.loads(zin.read(prefix + "manifest.json").decode("utf-8-sig"))
        actions = manifest.get("actions") or []
        videos = []
        for i, act in enumerate(actions):
            rel = (act.get("file") or "").lstrip("./")
            if rel.lower().endswith(".webm"):
                videos.append((i, prefix + rel, rel))
        if not videos:
            print(f"[skip] {os.path.basename(args.input)}: 非视频形象包（无 .webm 动作），不需要 HEVC 版")
            return

        out_dir = os.path.dirname(os.path.abspath(args.output))
        os.makedirs(out_dir, exist_ok=True)
        tmp_out = args.output + ".part"

        with tempfile.TemporaryDirectory(prefix="pack-hevc-") as work:
            jobs = []
            mov_of_rel = {}
            for seq, (i, entry_name, rel) in enumerate(videos):
                if entry_name not in zin.namelist():
                    raise SystemExit(f"清单里的动作文件不在包里：{rel}")
                webm_path = os.path.join(work, f"{seq}.webm")
                with zin.open(entry_name) as src, open(webm_path, "wb") as dst:
                    dst.write(src.read())
                mov_rel = rel[:-5] + ".mov"
                mov_path = os.path.join(work, f"{seq}.mov")
                fps = int(actions[i].get("fps") or 12)
                gop = max(1, int(round(args.keyframe_seconds * fps)))
                jobs.append((seq, webm_path, mov_path, fps, gop, rel, mov_rel))
                mov_of_rel[rel] = mov_rel

            print(f"[{manifest.get('id')}] 转码 {len(jobs)} 个动作 -> HEVC-with-Alpha（jobs={args.jobs}）")
            results = {}
            with ThreadPoolExecutor(max_workers=max(1, args.jobs)) as pool:
                futs = {
                    pool.submit(
                        encode_one,
                        (seq, webm_path, mov_path, fps),
                        args.ffmpeg, args.encoder, args.width, args.height,
                        args.video_quality, args.alpha_quality, gop,
                    ): (rel, mov_rel, mov_path)
                    for seq, webm_path, mov_path, fps, gop, rel, mov_rel in jobs
                }
                done = 0
                for fut in as_completed(futs):
                    rel, mov_rel, mov_path = futs[fut]
                    idx, size = fut.result()
                    results[idx] = (mov_path, mov_rel, size)
                    done += 1
                    if done % 20 == 0 or done == len(futs):
                        print(f"  进度 {done}/{len(futs)}")

            new_actions = []
            for i, act in enumerate(actions):
                item = dict(act)
                rel = (item.get("file") or "").lstrip("./")
                if rel in mov_of_rel:
                    item["file"] = mov_of_rel[rel]
                new_actions.append(item)
            manifest["actions"] = new_actions
            manifest_bytes = (json.dumps(manifest, ensure_ascii=False, indent=2) + "\n").encode("utf-8")

            old_video_entries = {entry for _, entry, _ in videos}
            with zipfile.ZipFile(tmp_out, "w", zipfile.ZIP_DEFLATED, compresslevel=6) as zout:
                for info in zin.infolist():
                    name = info.filename
                    if info.is_dir() or name == prefix + "manifest.json":
                        continue
                    if prefix and not name.startswith(prefix):
                        continue
                    rel = name[len(prefix):]
                    if name in old_video_entries or rel in mov_of_rel:
                        continue
                    data = zin.read(name)
                    comp = zipfile.ZIP_STORED if rel.lower().endswith(STORE_EXT) else zipfile.ZIP_DEFLATED
                    zi = zipfile.ZipInfo(rel)
                    zi.compress_type = comp
                    zi.external_attr = 0o644 << 16
                    zout.writestr(zi, data, compress_type=comp, compresslevel=6)
                for idx in sorted(results):
                    mov_path, mov_rel, _ = results[idx]
                    zi = zipfile.ZipInfo(mov_rel)
                    zi.compress_type = zipfile.ZIP_STORED
                    zi.external_attr = 0o644 << 16
                    zout.writestr(zi, open(mov_path, "rb").read(), compress_type=zipfile.ZIP_STORED)
                zi = zipfile.ZipInfo("manifest.json")
                zi.compress_type = zipfile.ZIP_DEFLATED
                zi.external_attr = 0o644 << 16
                zout.writestr(zi, manifest_bytes, compress_type=zipfile.ZIP_DEFLATED, compresslevel=6)

        # 产物自检：清单里的动作文件/封面必须都在，且不再引用 .webm
        with zipfile.ZipFile(tmp_out) as check:
            names = set(check.namelist())
            m = json.loads(check.read("manifest.json").decode("utf-8"))
            if not isinstance(m.get("actions"), list) or len(m["actions"]) != len(actions):
                raise SystemExit("产物 manifest 动作数量不一致")
            for a in m["actions"]:
                f = a.get("file") or ""
                if f.lower().endswith(".webm"):
                    raise SystemExit(f"产物仍引用 .webm：{f}")
                if f not in names:
                    raise SystemExit(f"产物缺少动作文件：{f}")
            if m.get("cover") and m["cover"] not in names:
                raise SystemExit(f"产物缺少封面：{m['cover']}")
            for mem in (m.get("dialogue") or {}).get("memes") or []:
                if mem.get("file") and mem["file"] not in names:
                    raise SystemExit(f"产物缺少梗图：{mem['file']}")
        os.replace(tmp_out, args.output)

    in_mb = os.path.getsize(args.input) / 1048576
    out_mb = os.path.getsize(args.output) / 1048576
    print(f"[{manifest.get('id')}] 完成 {len(videos)} 个动作：{in_mb:.1f} MB -> {out_mb:.1f} MB")
    print(f"SHA256  {sha256_file(args.output)}  {os.path.basename(args.output)}")


if __name__ == "__main__":
    main()
