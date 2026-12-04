#!/usr/bin/env python3
"""pypdfium2 解析脚本：渲染 PDF 页面图为 PNG，并提取字符级坐标文本。

被 Go 后端通过 os/exec 调用。输入 PDF 路径 + 输出目录 + 标签(tag)，
输出：
  - <outdir>/<tag>_p<n>.png  每页页面图（scale=2，对应 Python 版 zoom=2.0）
  - stdout 打印 JSON：{"pages":[{index,width,height,lines:[{text,bbox,chars}]}]}

坐标系：输出统一为「原点左上、Y 向下」的 [x0,y0,x1,y1]，与 Python 版一致。
"""
import json
import sys

import pypdfium2 as pdfium

SCALE = 2.0  # 与 Python 版 zoom=2.0 一致


def charbox_to_xyxy(box, page_h):
    """pypdfium2 charbox 为 [left, bottom, right, top]（原点左下，Y 向上）
    → 转换为 [x0, y0, x1, y1]（原点左上，Y 向下）。"""
    left, bottom, right, top = box
    return [round(left, 2), round(page_h - top, 2),
            round(right, 2), round(page_h - bottom, 2)]


def group_lines(chars):
    """把字符列表按行聚合。chars: [(text, bbox)]，bbox 为 [x0,y0,x1,y1]。
    同一行：y 中心接近（容差取行高的一半）。行内按 x 排序。"""
    if not chars:
        return []
    # 过滤孤立空格（高度≈0 的空格字符，来自 PDF 排版，会干扰行分组）
    chars = [(t, b) for t, b in chars
             if not (t == " " and (b[3] - b[1]) < 0.5)]
    if not chars:
        return []
    # 按 y 中心排序，贪心分组
    items = []
    for text, box in chars:
        cx = (box[0] + box[2]) / 2
        cy = (box[1] + box[3]) / 2
        h = box[3] - box[1]
        items.append((cy, cx, h, text, box))
    items.sort(key=lambda t: (t[0], t[1]))

    # 用中位数行高作为容差基准，避免连字符/小字符干扰容差计算
    heights = sorted(t[2] for t in items if t[2] > 0.5)
    med_h = heights[len(heights) // 2] if heights else 10.0

    lines = []
    cur = []
    for cy, cx, h, text, box in items:
        if cur:
            # 与当前行首字符的 y 中心差是否在容差内
            ref_cy = cur[0][0]
            tol = max(med_h, h) * 0.6
            if abs(cy - ref_cy) <= tol:
                cur.append((cy, cx, h, text, box))
                continue
        if cur:
            lines.append(cur)
        cur = [(cy, cx, h, text, box)]
    if cur:
        lines.append(cur)

    out = []
    for line in lines:
        line.sort(key=lambda t: t[1])  # 行内按 x 排序
        text = "".join(t[3] for t in line)
        if not text.strip():
            continue
        x0 = min(t[4][0] for t in line)
        y0 = min(t[4][1] for t in line)
        x1 = max(t[4][2] for t in line)
        y1 = max(t[4][3] for t in line)
        chars = [[t[3], t[4]] for t in line if t[3] != " "]
        out.append({"text": text, "bbox": [round(x0, 2), round(y0, 2),
                                           round(x1, 2), round(y1, 2)],
                    "chars": chars})
    return out


def main():
    pdf_path, outdir, tag = sys.argv[1], sys.argv[2], sys.argv[3]
    pdf = pdfium.PdfDocument(pdf_path)
    try:
        pages = []
        for i, page in enumerate(pdf, start=1):
            w, h = page.get_size()
            # 渲染页面图
            bmp = page.render(scale=SCALE)
            img = bmp.to_pil()
            img.save(f"{outdir}/{tag}_p{i}.png")
            # 提取字符级坐标
            tp = page.get_textpage()
            chars = []
            n = tp.count_chars()
            for ci in range(n):
                ch = tp.get_text_range(ci, 1)
                if not ch or ch in "\n\r\t":
                    continue
                box = charbox_to_xyxy(tp.get_charbox(ci), h)
                chars.append((ch, box))
            lines = group_lines(chars)
            pages.append({"index": i, "width": round(w, 2),
                          "height": round(h, 2), "lines": lines})
        print(json.dumps({"pages": pages}, ensure_ascii=False))
    finally:
        pdf.close()


if __name__ == "__main__":
    main()