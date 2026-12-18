#!/usr/bin/env python3
"""Reporter voices for the Brobots chat page."""
from __future__ import annotations

import json
import os
import subprocess
import sys
import tempfile
import wave
from pathlib import Path

SAMPLE_RATE = 24000  # Kokoro's output rate


def wav_duration_seconds(path: Path) -> float:
    try:
        with wave.open(str(path), "rb") as handle:
            return handle.getnframes() / float(handle.getframerate())
    except wave.Error:
        import soundfile as sf

        info = sf.info(str(path))
        return info.frames / float(info.samplerate)


# The mouth shape of each of Kokoro's sounds (the Cozmos' eight: cozmo_keep.py SHAPES); any other consonant is E.
MOUTH = {sound: shape for shape, sounds in {
    "M": "mbp", "F": "fv", "T": "\u03b8\u00f0", "L": "l", "O": "\u0254OYQu\u028a\u025cw\u0279\u0283\u0292\u02a7\u02a4",
    "A": "\u00e6\u0251a\u0259\u028c\u0250IWh", "R": ".,;:!?\u2014\u2026"}.items() for sound in sounds}
NOT_SOUNDS = " \u02c8\u02cc\u02d0\"()\u201c\u201d"  # a space, a stress mark: the mouth stays as it was


def mouth_shapes(result):
    """the mouth through a voice line, one letter per 1/40 s: each sound's shape for as long as Kokoro gives that sound."""
    durations, sounds = result.pred_dur, result.phonemes
    if durations is None or len(durations) != len(sounds) + 2:  # its start and end count too
        return ""
    durations = [int(n) for n in durations]
    out, now = ["R" * durations[0]], "R"
    for sound, n in zip(sounds, durations[1:]):
        if sound not in NOT_SOUNDS:
            now = MOUTH.get(sound, "E")
        out.append(now * n)
    return "".join(out) + "R" * durations[-1]


def synthesize(pipeline, text, voice, out_wav, speed):
    """One voice line, at the talking speed from Wire-Pod; its word times and its mouth."""
    import numpy as np
    import soundfile as sf

    parts, words, mouth, offset = [], [], "", 0.0
    for result in pipeline(text, voice=voice, speed=speed, split_pattern=r"\n+"):
        audio = np.asarray(result.audio)
        for token in (getattr(result, "tokens", None) or []):
            if token.start_ts is None or token.end_ts is None:
                continue
            words.append({"t": token.text, "s": round(offset + token.start_ts, 3), "e": round(offset + token.end_ts, 3)})
        parts.append(audio)
        mouth += mouth_shapes(result)
        offset += len(audio) / SAMPLE_RATE
    if not parts:
        raise RuntimeError(f"Kokoro produced no audio for {text!r}")
    out_wav.parent.mkdir(parents=True, exist_ok=True)
    sf.write(str(out_wav), np.concatenate(parts), SAMPLE_RATE)
    if out_wav.stat().st_size <= 44:
        raise RuntimeError(f"empty voice WAV: {out_wav}")
    return words, mouth


def finish_voice(out_wav, words, mouth):
    """every new voice, after its pitch and robot effect, is levelled (sox norm -3), then timed by ear on that finished file - Vosk (Wire-Pod's speech model) listens, each word takes the heard word's times (align_heard)."""
    try:
        levelled = out_wav.with_name(out_wav.stem + ".level.wav")
        subprocess.run(["sox", str(out_wav), str(levelled), "norm", "-3"], check=True, capture_output=True)
        levelled.replace(out_wav)
    except Exception:  # noqa: BLE001 - no sox: the voice as made.
        pass
    aligner = "kokoro"
    if VOSK.get("model") is not None:
        try:
            words = heard_times(out_wav, words)
            aligner = "vosk"
        except Exception:  # noqa: BLE001 - Kokoro's times then.
            pass
    out_wav.with_suffix(".words.json").write_text(json.dumps({"aligner": aligner, "levelled": True, "words": words, "mouth": mouth}))


VOSK = {"model": None}
HOME = Path(os.environ.get("GOPOD_HOME") or Path.home())
VOSK_MODEL = HOME / "wire-pod/vosk/models/en-US/model"


def load_vosk():
    try:
        try:
            import vosk  # noqa: F401
        except ImportError:
            sys.path.append(str(HOME / ".local/lib/python3.10/site-packages"))
        from vosk import Model, SetLogLevel
        SetLogLevel(-1)
        VOSK["model"] = Model(str(VOSK_MODEL))
    except Exception:  # noqa: BLE001 - no Vosk: Kokoro's times.
        VOSK["model"] = None


def heard_times(wav, words):
    """Kokoro's word list with each word's times from what Vosk hears in the WAV."""
    import re
    import subprocess
    from vosk import KaldiRecognizer
    rec = KaldiRecognizer(VOSK["model"], 16000)
    rec.SetWords(True)
    pcm = subprocess.run(["ffmpeg", "-hide_banner", "-loglevel", "error", "-i", str(wav), "-ac", "1", "-ar", "16000",
                          "-f", "s16le", "-"], capture_output=True, check=True).stdout
    heard = []
    for i in range(0, len(pcm), 8000):
        if rec.AcceptWaveform(pcm[i:i + 8000]):
            heard += json.loads(rec.Result()).get("result", [])
    heard += json.loads(rec.FinalResult()).get("result", [])
    return align_heard(words, heard)


NEAR_SECONDS = 1.0


def align_heard(words, heard):
    """GOLDEN, the one highlight gear: Kokoro's words with Vosk's heard times, one rule - the words said as written ("Intel", "battery") are matched to the heard words in order (the longest common run, anywhere in the line, no look-ahead window, no partial matches); every other word ("404" said four oh four, "P-N-F-T" said P N F T) and every mark shares the time between the matched words around it, by its length."""
    import re
    norm = lambda t: re.sub(r"[^a-z0-9]+", "", str(t).lower())
    wi = [i for i, w in enumerate(words) if norm(w["t"])]
    a = [norm(words[i]["t"]) for i in wi]
    b = [norm(h["word"]) for h in heard]
    kok = [float(words[i]["s"]) for i in wi]
    kok_end = max([float(w["e"]) for w in words] or [0.0])
    heard_end = max([float(h["end"]) for h in heard] or [0.0])
    stretch = heard_end / kok_end if kok_end > 0 and heard_end > 0 else 1.0
    near = lambda i, j: abs(float(heard[j]["start"]) - kok[i] * stretch) <= NEAR_SECONDS
    same = lambda i, j: a[i] and a[i] == b[j] and near(i, j)
    n, m = len(a), len(b)
    L = [[0] * (m + 1) for _ in range(n + 1)]
    for i in range(n - 1, -1, -1):
        for j in range(m - 1, -1, -1):
            L[i][j] = L[i + 1][j + 1] + 1 if same(i, j) else max(L[i + 1][j], L[i][j + 1])
    out = [{"t": w["t"], "s": None, "e": None, "k": max(float(w["e"]) - float(w["s"]), 0.05)} for w in words]
    i = j = 0
    while i < n and j < m:
        if same(i, j):
            k = wi[i]
            out[k]["s"], out[k]["e"] = round(float(heard[j]["start"]), 3), round(float(heard[j]["end"]), 3)
            i, j = i + 1, j + 1
        elif L[i + 1][j] >= L[i][j + 1]:
            i += 1
        else:
            j += 1
    return _share_gaps(out, norm)


def _share_gaps(out, norm):
    """The words between two matched words share that time by their length
    (letters); a mark sits where the word before it ends. After the last matched
    word, each takes its own Kokoro length."""
    i = 0
    while i < len(out):
        if out[i]["s"] is not None:
            i += 1
            continue
        j = i
        while j < len(out) and out[j]["s"] is None:
            j += 1
        start = out[i - 1]["e"] if i > 0 else 0.0
        weights = [len(norm(out[k]["t"])) for k in range(i, j)]
        if j < len(out):
            span = max(0.0, out[j]["s"] - start)
            total = sum(weights) or 1
            per = [span * w / total for w in weights]
        else:
            per = [out[k]["k"] if weights[k - i] else 0.0 for k in range(i, j)]
        at = start
        for k in range(i, j):
            out[k]["s"], out[k]["e"] = round(at, 3), round(at + per[k - i], 3)
            at += per[k - i]
        i = j
    for w in out:
        w.pop("k", None)
    return out


def heard_words(wav):
    """every word Vosk hears in a recording, with its times - the words the line was transcribed from."""
    import subprocess
    from vosk import KaldiRecognizer
    rec = KaldiRecognizer(VOSK["model"], 16000)
    rec.SetWords(True)
    pcm = subprocess.run(["ffmpeg", "-hide_banner", "-loglevel", "error", "-i", str(wav), "-ac", "1", "-ar", "16000",
                          "-f", "s16le", "-"], capture_output=True, check=True).stdout
    heard = []
    for i in range(0, len(pcm), 8000):
        if rec.AcceptWaveform(pcm[i:i + 8000]):
            heard += json.loads(rec.Result()).get("result", [])
    heard += json.loads(rec.FinalResult()).get("result", [])
    return [{"t": h["word"], "s": round(float(h["start"]), 3), "e": round(float(h["end"]), 3)} for h in heard]


def main() -> int:
    from kokoro import KPipeline

    pipeline = KPipeline(lang_code="a", repo_id="hexgrad/Kokoro-82M")
    load_vosk()
    with tempfile.TemporaryDirectory(prefix="gopod_reporter_warm_") as tmp:
        try:
            synthesize(pipeline, "Ready.", "af_bella", Path(tmp) / "warm.wav", 1.0)
        except Exception:  # noqa: BLE001 - a failed warm-up only means a slower first line.
            pass
    print(json.dumps({"ready": True}), flush=True)
    for raw in sys.stdin:
        raw = raw.strip()
        if not raw:
            continue
        try:
            job = json.loads(raw)
            if job.get("align"):
                wav = Path(job["align"])
                words = heard_words(wav) if VOSK.get("model") is not None else []
                wav.with_suffix(".words.json").write_text(json.dumps({"aligner": "vosk", "words": words}))
                print(json.dumps({"ok": True, "seconds": wav_duration_seconds(wav)}), flush=True)
                continue
            out = Path(job["out"])
            words, mouth = synthesize(pipeline, job["text"], job["voice"], out, float(job.get("speed") or 1.03))
            pitch = float(job.get("pitch_cents") or 0)
            if pitch:
                shifted = out.with_name(out.stem + ".pitch.wav")
                subprocess.run(["sox", str(out), str(shifted), "pitch", f"{pitch:.0f}"], check=True, capture_output=True)
                shifted.replace(out)
            chain = str(job.get("fx_chain") or "").split()
            wet = float(job.get("fx_wet") or 0)
            if chain and 0 < wet:
                fx = out.with_name(out.stem + ".fx.wav")
                mixed = out.with_name(out.stem + ".mix.wav")
                subprocess.run(["sox", str(out), str(fx), *chain], check=True, capture_output=True)
                subprocess.run(["sox", "-m", "-v", f"{max(0.0, 1 - wet):.2f}", str(out), "-v", f"{min(wet, 1.0):.2f}", str(fx), str(mixed), "norm", "-3"], check=True, capture_output=True)
                fx.unlink(missing_ok=True)
                mixed.replace(out)
            finish_voice(out, words, mouth)
            seconds = wav_duration_seconds(out)
            print(json.dumps({"ok": True, "seconds": seconds}), flush=True)
        except Exception as exc:  # noqa: BLE001 - never leave Wire-Pod waiting.
            print(json.dumps({"ok": False, "error": f"{type(exc).__name__}: {exc}"}), flush=True)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
