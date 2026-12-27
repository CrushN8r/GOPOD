"""our own short rendition of the 2001 opening (Also sprach Zarathustra, Strauss 1896, the music public domain):
the rising C - G - C, the major-minor chord, the drums; then again, the minor-major; then the climb to the big C chord."""
import numpy as np, wave, sys
R = 22050
def tone(freqs, secs, vol=0.3, attack=0.06, release=0.35, bright=6):
    t = np.arange(int(R * secs)) / R
    out = np.zeros_like(t)
    for f in freqs:
        for h in range(1, bright + 1):  # brassy: many overtones, the higher ones softer
            out += np.sin(2 * np.pi * f * h * t) / h ** 1.2
    env = np.minimum(1, t / attack) * np.minimum(1, (secs - t) / release).clip(0, 1)
    return out / max(1, len(freqs)) * env * vol
def drum(f, secs=0.22, vol=0.5):
    t = np.arange(int(R * secs)) / R
    return np.sin(2 * np.pi * f * t) * np.exp(-t * 14) * vol + np.random.randn(len(t)) * np.exp(-t * 40) * 0.08
song = np.zeros(int(R * 30))
def put(x, at):
    i = int(R * at); song[i:i + len(x)] += x[:len(song) - i]
C4, G4, C5, E5, Eb5, A5, B5, C6, G5, E6 = 261.6, 392.0, 523.3, 659.3, 622.3, 880.0, 987.8, 1046.5, 784.0, 1318.5
put(tone([130.8], 29.5, 0.12, attack=1.5, release=2, bright=3), 0)   # the low hum under it all
at = 1.5
for phrase in range(3):
    put(tone([C4], 1.4), at); put(tone([G4], 1.4), at + 1.5); put(tone([C5], 1.0), at + 3.0)
    if phrase == 0:
        put(tone([C5, E5, G5], 0.6, 0.35), at + 4.0); put(tone([C5, Eb5, G5], 1.6, 0.35), at + 4.6)
    elif phrase == 1:
        put(tone([C5, Eb5, G5], 0.6, 0.35), at + 4.0); put(tone([C5, E5, G5], 1.6, 0.35), at + 4.6)
    else:
        put(tone([A5, C6, E6], 1.0, 0.35), at + 4.0); put(tone([B5, D6 := 1174.7, G5], 0.8, 0.35), at + 5.0)
        put(tone([C5, E5, G5, C6], 4.0, 0.4, release=1.5), at + 5.8)
    for k in range(8):  # the drums: G, C, G, C ...
        put(drum(196.0 if k % 2 == 0 else 130.8), at + 6.3 + k * 0.28)
    at += 8.6
song = song / np.abs(song).max() * 0.9
with wave.open(sys.argv[1], "wb") as w:
    w.setnchannels(1); w.setsampwidth(2); w.setframerate(R)
    w.writeframes((song * 32767).astype("<i2").tobytes())
