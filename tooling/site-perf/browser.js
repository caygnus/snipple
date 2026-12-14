const load = (b64) =>
  new Promise((resolve, reject) => {
    const img = new Image();
    img.onload = () => resolve(img);
    img.onerror = reject;
    img.src = `data:image/png;base64,${b64}`;
  });
const pixels = (img, w, h) => {
  const c = document.createElement("canvas");
  c.width = w;
  c.height = h;
  const x = c.getContext("2d", { willReadFrequently: true });
  x.drawImage(img, 0, 0);
  return x.getImageData(0, 0, w, h);
};

globalThis.__perf = {
  settle(at) {
    for (const a of document.getAnimations()) {
      if (a.timeline !== document.timeline) continue;
      if (a.effect?.getComputedTiming().endTime === Infinity) {
        a.pause();
        a.currentTime = at;
      } else {
        a.finish();
      }
    }
  },

  seek(t) {
    for (const a of document.getAnimations()) {
      if (a.timeline !== document.timeline) continue;
      if (a instanceof CSSAnimation) {
        a.pause();
        a.currentTime = t;
      } else if (a.effect?.getComputedTiming().endTime !== Infinity) {
        a.finish();
      }
    }
  },

  sample(selectors) {
    return selectors.flatMap((sel) =>
      [...document.querySelectorAll(sel)].map((el, i) => {
        const r = el.getBoundingClientRect();
        return {
          sel,
          i,
          rect: [r.left, r.top, r.width, r.height],
          transform: getComputedStyle(el).transform,
        };
      }),
    );
  },

  async compose({ olds, news, labels, cell, cols }) {
    const frames = [];
    const cells = [];
    for (let i = 0; i < labels.length; i++) {
      const [a, b] = await Promise.all([load(olds[i]), load(news[i])]);
      const w = Math.max(a.width, b.width);
      const h = Math.max(a.height, b.height);
      const pa = pixels(a, w, h);
      const pb = pixels(b, w, h);
      const diff = new ImageData(w, h);
      let maxDelta = 0;
      let diffPx = 0;
      for (let p = 0; p < pa.data.length; p += 4) {
        let d = 0;
        for (let k = 0; k < 4; k++)
          d = Math.max(d, Math.abs(pa.data[p + k] - pb.data[p + k]));
        maxDelta = Math.max(maxDelta, d);
        const hit = d > 32;
        if (hit) diffPx++;
        diff.data[p] = hit ? 255 : pb.data[p] * 0.25 + 190;
        diff.data[p + 1] = hit ? 0 : pb.data[p + 1] * 0.25 + 190;
        diff.data[p + 2] = hit ? 0 : pb.data[p + 2] * 0.25 + 190;
        diff.data[p + 3] = 255;
      }
      const dc = document.createElement("canvas");
      dc.width = w;
      dc.height = h;
      dc.getContext("2d").putImageData(diff, 0, 0);
      cells.push([a, b, dc, w, h]);
      frames.push({
        label: labels[i],
        maxDelta,
        diffPx,
        sizeMismatch: a.width !== b.width || a.height !== b.height,
      });
    }
    const scale = Math.min(1, cell / Math.max(...cells.map((c) => c[3])));
    const cellH = Math.ceil(Math.max(...cells.map((c) => c[4])) * scale);
    const groupH = 3 * (cellH + 16) + 8;
    const groups = Math.ceil(cells.length / cols);
    const out = document.createElement("canvas");
    out.width = Math.min(cols, cells.length) * (cell + 6) + 36;
    out.height = groups * groupH;
    const ctx = out.getContext("2d");
    ctx.fillStyle = "#fff";
    ctx.fillRect(0, 0, out.width, out.height);
    ctx.font = "11px monospace";
    for (const [i, [a, b, dc, w, h]] of cells.entries()) {
      const gx = 36 + (i % cols) * (cell + 6);
      const gy = Math.floor(i / cols) * groupH;
      for (const [row, name] of ["old", "new", "diff"].entries()) {
        const y = gy + row * (cellH + 16) + 14;
        ctx.fillStyle = "#000";
        if (i % cols === 0) ctx.fillText(name, 2, y + 12);
        if (row === 0) ctx.fillText(labels[i], gx, y - 3);
        ctx.drawImage([a, b, dc][row], gx, y, w * scale, h * scale);
        ctx.strokeStyle = "#ccc";
        ctx.strokeRect(gx, y, w * scale, h * scale);
      }
    }
    return { png: out.toDataURL("image/png").split(",")[1], frames };
  },
};
