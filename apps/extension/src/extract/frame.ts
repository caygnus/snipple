const LONG_SIDE = 1280;

const area = (v: HTMLVideoElement) => v.videoWidth * v.videoHeight;

export const captureFrame = (doc: Document): string | undefined => {
  try {
    const ready = [...doc.querySelectorAll("video")].filter(
      (v) => v.readyState >= 2 && v.videoWidth > 0 && v.videoHeight > 0,
    );
    const playing = ready.filter((v) => !v.paused && !v.ended);
    const video = (playing.length ? playing : ready).sort(
      (a, b) => area(b) - area(a),
    )[0];
    if (!video) return undefined;
    const scale = Math.min(
      1,
      LONG_SIDE / Math.max(video.videoWidth, video.videoHeight),
    );
    const canvas = doc.createElement("canvas");
    canvas.width = Math.max(1, Math.round(video.videoWidth * scale));
    canvas.height = Math.max(1, Math.round(video.videoHeight * scale));
    const ctx = canvas.getContext("2d");
    if (!ctx) return undefined;
    ctx.drawImage(video, 0, 0, canvas.width, canvas.height);
    return canvas.toDataURL("image/jpeg", 0.85);
  } catch {
    return undefined;
  }
};
