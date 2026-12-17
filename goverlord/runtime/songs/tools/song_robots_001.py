#!/usr/bin/env python3
import importlib.util
import json
import os
import re
import subprocess
import threading
import time
import types
import unicodedata
import urllib.parse
import urllib.request
from pathlib import Path


WIREPOD_CHIPPER_ROOT = Path(os.getenv("GOPOD_WIREPOD_CHIPPER_ROOT", "/home/goverlord/wire-pod/chipper")).expanduser()
GOPOD_CHIPPER_ROOT = Path(
    os.getenv("GOPOD_OVERLAY_CHIPPER", str(Path(__file__).resolve().parents[3] / "wire_pod_overlay" / "chipper"))
).expanduser()
GOPOD_REPO_ROOT = Path(os.getenv("GOPOD_REPO_ROOT", "/home/goverlord/crushn8r_git/GOPOD")).expanduser()
# The speech rules card: the pronunciation list and the song speech rules.
SPEECH_RULES_PATH = GOPOD_CHIPPER_ROOT / "gopod_probes/speech/speech_rules.md"
SPEECH_PRONUNCIATION_REGISTRY_PATH = Path(
    os.getenv("GOPOD_SPEECH_PRONUNCIATION_REGISTRY", str(SPEECH_RULES_PATH))
).expanduser()
SONG_SPEECH_RULES_PATH = Path(os.getenv("GOPOD_SONG_SPEECH_RULES", str(SPEECH_RULES_PATH))).expanduser()
GOPOD_ANIMATION_VOCAB_PATH = Path(
    os.getenv("GOPOD_ANIMATION_VOCAB_PATH", str(GOPOD_CHIPPER_ROOT / "animation_vocab.json"))
).expanduser()

WIREPOD_BASE_URL = os.getenv("GOPOD_WIREPOD_BASE_URL")
BROBOT_1_SERIAL = os.getenv("GOPOD_BROBOT_1_SERIAL", "ESN01")
BROBOT_2_SERIAL = os.getenv("GOPOD_BROBOT_2_SERIAL", "ESN02")
BROBOTS_SOLO = False
try:
    _now = json.loads((Path(__file__).resolve().parents[3] / "wire_pod_overlay/chipper/gopod_brobots_now.json").read_text())
    if not os.getenv("GOPOD_BROBOT_1_SERIAL") and _now.get("brobot_1"):
        BROBOT_1_SERIAL = _now["brobot_1"]
    if not os.getenv("GOPOD_BROBOT_2_SERIAL") and _now.get("brobot_2"):
        BROBOT_2_SERIAL = _now["brobot_2"]
    BROBOTS_SOLO = bool(_now.get("solo"))
except (OSError, ValueError):
    pass


RESTART_WIREPOD_BEFORE_RUN = os.getenv("GOPOD_RESTART_WIREPOD_BEFORE_RUN", "0") == "1"
WIREPOD_POST_RESTART_SETTLE_SECONDS = float(os.getenv("GOPOD_WIREPOD_POST_RESTART_SETTLE_SECONDS", "4"))
ROBOT_SPEECH_CHUNK_LIMIT = int(os.getenv("GOPOD_ROBOT_SPEECH_CHUNK_LIMIT", "420") or "420")


REQUIRED_SONG_SPEECH_RULES_KEYS = (
    "turn_voice_engine",
    "voice_engines",
    "speech_cleanup_rules",
    "trigger_phrase_punctuation_soften",
    "inline_emphasis_punctuation_rule",
    "speaker_visual_cue",
    "animation_mode",
    "animation_lane",
    "movements",
    "generation_defaults",
)


def resolve_voice_engine(engine_key, scaffold, required_for=None):
    registry = (scaffold or {}).get("voice_engines", {})
    entry = registry.get(engine_key)
    if entry is None:
        raise RuntimeError(f"BLOCKED: voice engine {engine_key!r} is not in the voice_engines registry")
    if entry.get("readiness") != "ready":
        reason = entry.get("readiness_reason", "not marked ready")
        raise RuntimeError(f"BLOCKED: voice engine {engine_key!r} is not ready for use: {reason}")
    if required_for and required_for not in (entry.get("wired_for") or []):
        raise RuntimeError(
            f"BLOCKED: voice engine {engine_key!r} is ready but not wired for "
            f"{required_for!r} (wired_for={entry.get('wired_for')})"
        )
    return entry


def status(message):
    print(f"STATUS: {message}", flush=True)


def load_named_json_block(path, block_id):
    text = Path(path).read_text(encoding="utf-8")
    pattern = re.compile(rf"```json\s+{re.escape(block_id)}\s*\n(.*?)\n```", re.DOTALL)
    match = pattern.search(text)
    if not match:
        raise RuntimeError(f"BLOCKED: {block_id} block missing at {path}")
    return json.loads(match.group(1))


def load_song_speech_rules(scaffold_path=SONG_SPEECH_RULES_PATH):
    try:
        path = Path(scaffold_path)
        if path.suffix.lower() in {".md", ".markdown"}:
            payload = load_named_json_block(path, "SONG_SPEECH_RULES_001")
        else:
            payload = json.loads(path.read_text(encoding="utf-8"))
    except (OSError, json.JSONDecodeError) as exc:
        raise RuntimeError(f"BLOCKED: song speech rules is not loadable at {scaffold_path}: {exc}") from exc
    if not isinstance(payload, dict):
        raise RuntimeError(f"BLOCKED: song speech rules must be a JSON object at {scaffold_path}")
    missing = [key for key in REQUIRED_SONG_SPEECH_RULES_KEYS if key not in payload]
    if missing:
        raise RuntimeError(f"BLOCKED: song speech rules missing keys at {scaffold_path}: {', '.join(missing)}")
    return payload


_ANIMATION_VOCAB_TOKENS_CACHE = None
_ANIMATION_VOCAB_ALIASES_CACHE = None


def _load_animation_vocab_raw():
    try:
        return json.loads(GOPOD_ANIMATION_VOCAB_PATH.read_text(encoding="utf-8"))
    except (OSError, json.JSONDecodeError) as exc:
        raise RuntimeError(
            f"BLOCKED: animation vocabulary is not loadable at {GOPOD_ANIMATION_VOCAB_PATH}: {exc}"
        ) from exc


def action_parameters(scaffold=None):
    global _ANIMATION_VOCAB_TOKENS_CACHE
    if _ANIMATION_VOCAB_TOKENS_CACHE is None:
        vocab = _load_animation_vocab_raw()
        clean = {
            str(tok.get("name", "")).strip()
            for tok in vocab.get("tokens", [])
            if tok.get("verified") and str(tok.get("name", "")).strip()
        }
        _ANIMATION_VOCAB_TOKENS_CACHE = clean or {"thinking"}
    return _ANIMATION_VOCAB_TOKENS_CACHE


def animation_aliases(scaffold=None):
    global _ANIMATION_VOCAB_ALIASES_CACHE
    if _ANIMATION_VOCAB_ALIASES_CACHE is None:
        vocab = _load_animation_vocab_raw()
        aliases = vocab.get("aliases", {})
        _ANIMATION_VOCAB_ALIASES_CACHE = {
            str(k).strip().lower(): str(v).strip()
            for k, v in aliases.items()
            if str(k).strip() and str(v).strip()
        }
    return _ANIMATION_VOCAB_ALIASES_CACHE


def resolve_animation_token(action, scaffold=None):
    valid = action_parameters(scaffold)
    candidate = str(action or "").strip()
    if candidate in valid:
        return candidate
    canonical = animation_aliases(scaffold).get(candidate.lower())
    if canonical in valid:
        return canonical
    return None


def resolve_animation_mode(mode_key, scaffold):
    registry = (scaffold or {}).get("animation_lane", {}).get("modes", {})
    entry = registry.get(mode_key)
    if entry is None:
        raise RuntimeError(f"BLOCKED: animation mode {mode_key!r} is not in the animation_lane.modes registry")
    if entry.get("readiness") != "ready":
        reason = entry.get("readiness_reason", "not marked ready")
        raise RuntimeError(f"BLOCKED: animation mode {mode_key!r} is not ready for use: {reason}")
    return entry


def describe_channels_used(display_text):
    used = [{"channel": "robot_speaker_tts", "payload_variant": "spoken", "send_kind": "content"}]
    if display_text:
        used.append({"channel": "channel_1_rich_display", "payload_variant": "display", "send_kind": "content"})
    return used


MOVEMENT_ENDPOINT_AXIS = {
    "/api-sdk/move_lift": "lift",
    "/api-sdk/move_head": "head",
    "/api-sdk/move_wheels": "wheels",
}


def resolve_movement_axis(axis_key, scaffold, required_for=None):
    registry = (scaffold or {}).get("movements", {})
    entry = registry.get(axis_key)
    if entry is None:
        raise RuntimeError(f"BLOCKED: movement axis {axis_key!r} is not in the movements registry")
    if entry.get("readiness") != "ready":
        reason = entry.get("readiness_reason", "not marked ready")
        raise RuntimeError(f"BLOCKED: movement axis {axis_key!r} is not ready for use: {reason}")
    if required_for and required_for not in (entry.get("wired_for") or []):
        raise RuntimeError(
            f"BLOCKED: movement axis {axis_key!r} is ready but not wired for {required_for!r}"
        )
    return entry


def validate_movement_sequence_ends_at_zero(sequence):
    steps = [s for s in sequence if isinstance(s, dict)]
    if not steps:
        return
    last_speed = steps[-1].get("speed", 0)
    try:
        last_speed = float(last_speed)
    except (TypeError, ValueError):
        raise RuntimeError(
            f"BLOCKED: movement sequence's last step has a non-numeric speed: {last_speed!r}"
        )
    if last_speed != 0:
        raise RuntimeError(
            f"BLOCKED: movement sequence does not end at speed 0 (last step speed={last_speed}) - "
            "explicit_zero is enforced, not just a convention."
        )


def default_action_parameter(scaffold=None):
    scaffold = scaffold or {}
    return scaffold.get("generation_defaults", {}).get("default_action_parameter", "thinking")


def robot_safe(text, action="thinking", scaffold=None):
    fallback_action = default_action_parameter(scaffold)
    action = action if action in action_parameters(scaffold) else fallback_action
    text = re.sub(r"\{\{[^}]*\}\}", "", " ".join(str(text).split())).strip()
    if not text:
        raise ValueError("empty robot speech is not allowed in live Section 1")
    return f"{action}... {text}"


def _load_speech_math_flatten():
    try:
        path = Path(__file__).resolve().parent / "speech_math_flatten_001.py"
        spec = importlib.util.spec_from_file_location("speech_math_flatten_001", str(path))
        mod = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(mod)
        return mod.flatten_math_for_speech
    except Exception as exc:  # noqa: BLE001 - never break speech over a missing helper
        print(f"SPEECH_MATH_FLATTEN_UNAVAILABLE {type(exc).__name__}: {exc}", flush=True)
        return lambda text: text


flatten_math_for_speech = _load_speech_math_flatten()


def strip_rich_text_for_voice(raw, scaffold=None):
    rules = cleanup_rules(scaffold)
    text = flatten_math_for_speech(str(raw))
    emoji_class = codepoint_class(rules.get("emoji_codepoint_ranges", []))
    if emoji_class:
        text = re.sub(f"[{emoji_class}]", " ", text)
    markdown_chars = str(rules.get("markdown_chars", ""))
    if markdown_chars:
        text = re.sub(f"[{re.escape(markdown_chars)}]+", " ", text)
    return text


def normalize_robot_safe(raw, scaffold=None):
    valid_actions = action_parameters(scaffold)
    raw = re.sub(r"\|\|\|[01C]\|\|\|", "", raw.strip())
    raw = re.sub(r"\{\{[^}]*\}\}", "", raw)
    raw = re.sub(r"(?i)\bVISIBLE LINE:\s*", "", raw)
    raw = re.sub(r"(?i)\bREVEAL IN RESPONSE:\s*", "", raw)
    raw = re.sub(r"(?i)\bVALUE TARGET:\s*", "", raw)
    raw = strip_rich_text_for_voice(raw, scaffold)
    action_pattern = "|".join(re.escape(action) for action in sorted(valid_actions, key=len, reverse=True))
    if re.match(rf"^({action_pattern})\.\.\. .+", raw):
        return raw, "none"
    cleaned = " ".join(raw.split())
    cleaned = re.sub(r"^actionParameter\s+", "", cleaned, flags=re.IGNORECASE).strip()
    if "..." in cleaned:
        action, spoken = cleaned.split("...", 1)
        resolved = resolve_animation_token(action.strip(), scaffold)
        if resolved:
            return robot_safe(spoken, resolved, scaffold), "deterministic"
    return robot_safe(cleaned, default_action_parameter(scaffold), scaffold), "deterministic"


def split_robot_safe_line(robot_safe_line, scaffold=None):
    if "..." in robot_safe_line:
        action, spoken = robot_safe_line.split("...", 1)
        resolved = resolve_animation_token(action.strip(), scaffold)
        if resolved:
            return resolved, spoken.strip()
    return default_action_parameter(scaffold), robot_safe_line.strip()


def load_pronunciation_registry(registry_path=SPEECH_PRONUNCIATION_REGISTRY_PATH):
    path = Path(registry_path)
    try:
        if path.suffix.lower() in {".md", ".markdown"}:
            return load_named_json_block(path, "SPEECH_PRONUNCIATION_REGISTRY_001")
        return json.loads(path.read_text(encoding="utf-8"))
    except (OSError, json.JSONDecodeError):
        return {}


def pronunciation_entries(registry_path=SPEECH_PRONUNCIATION_REGISTRY_PATH):
    payload = load_pronunciation_registry(registry_path)
    entries = payload.get("pronunciation_entries", []) if isinstance(payload, dict) else []
    if not isinstance(entries, list):
        entries = []
    clean_entries = []
    for entry in entries:
        if not isinstance(entry, dict):
            continue
        source = str(entry.get("from", ""))
        target = str(entry.get("to", ""))
        if source and target:
            clean_entries.append({"from": source, "to": target, "match_case": bool(entry.get("match_case")),
                                  "word_start": bool(entry.get("word_start")),
                                  "except": [str(x).lower() for x in entry.get("except") or []]})
    clean_entries.sort(key=lambda item: len(item["from"]), reverse=True)
    return clean_entries


def starred_pattern(word, vowels=""):
    """A word quoted for a regex, each "*" its own vowel from vowels, in order (or a "*" itself) - a public, starred entry ("sh*t", "i") matches the word said and the word written starred, never another word ("shot")."""
    left = list(vowels or "")
    def one(_m):
        if not left:
            return r"\*"
        v = left.pop(0)
        return "[" + v.lower() + v.upper() + r"\*]"
    return re.sub(r"\\\*", one, re.escape(word))


def apply_pronunciation_safety(text):
    speech = str(text or "")
    for entry in pronunciation_entries():
        source = entry["from"]
        target = entry["to"]
        flags = 0 if entry.get("match_case") else re.IGNORECASE
        if entry.get("word_start"):
            pattern = re.compile(rf"(?<!\w){starred_pattern(source, entry.get('vowels', ''))}(\w*)", flags)
            skip = entry.get("except") or []
            speech = pattern.sub(lambda m: m.group(0) if m.group(0).lower() in skip else target + m.group(1), speech)
            continue
        pattern = re.compile(rf"(?<!\w){starred_pattern(source, entry.get('vowels', ''))}(?!\w)", flags)
        speech = pattern.sub(target, speech)
    return speech


def soften_trigger_phrase_punctuation(text, scaffold=None):
    scaffold = scaffold or load_song_speech_rules()
    phrases = scaffold.get("trigger_phrase_punctuation_soften", [])
    if not isinstance(phrases, list):
        phrases = []
    softened = str(text or "")
    for phrase in phrases:
        terminal_pattern = re.compile(rf"{re.escape(phrase)}[!?]+['\"]?\s*$", re.IGNORECASE)
        if terminal_pattern.search(softened):
            continue
        softened = re.sub(
            rf"(['\"]?)({re.escape(phrase)})([!?]+)(['\"]?)",
            r"\1\2\4",
            softened,
            flags=re.IGNORECASE,
        )
    return softened


def clean_inline_emphasis_punctuation(text, scaffold=None):
    scaffold = scaffold or load_song_speech_rules()
    rule = scaffold.get("inline_emphasis_punctuation_rule", {})
    if not rule.get("enabled", False):
        return text
    cleaned = re.sub(r"\s+([!?])", r"\1", str(text))
    sentence_break_next = rule.get("sentence_break_next_pattern", "^[A-Z0-9]")

    def replace(match):
        punct = match.group(1)
        next_char = match.group(2)
        if re.match(sentence_break_next, next_char):
            return f"{punct} {next_char}"
        if rule.get("drop_punctuation_before_lowercase_continuation", True):
            return f" {next_char}"
        return f"{punct} {next_char}"

    return re.sub(r"([!?])\s+(\S)", replace, cleaned)


def cleanup_rules(scaffold=None):
    scaffold = scaffold or load_song_speech_rules()
    rules = scaffold.get("speech_cleanup_rules", {})
    return rules if isinstance(rules, dict) else {}


def codepoint_class(items):
    pieces = []
    for item in items:
        raw = str(item)
        if "-" in raw:
            start, end = raw.split("-", 1)
            pieces.append(f"\\U{int(start, 16):08X}-\\U{int(end, 16):08X}")
        else:
            pieces.append(f"\\u{int(raw, 16):04X}" if len(raw) <= 4 else f"\\U{int(raw, 16):08X}")
    return "".join(pieces)


def remove_configured_label_prefixes(text, labels):
    cleaned = text
    for label in labels:
        cleaned = re.sub(rf"(?i)\b{re.escape(str(label))}:\s*", " ", cleaned)
    return cleaned


_VIETNAMESE_KEEP_MARKS = {
    "̀",  # Dấu huyền
    "́",  # Dấu sắc
    "̃",  # Dấu ngã
    "̉",  # Dấu hỏi
    "̣",  # Dấu nặng
    "̂",  # Dấu mũ (â, ê, ô)
    "̛",  # Dấu ơ và ư
    "̆",  # Dấu trầm
}


def strip_diacritics_except_vietnamese(text):
    """Mirrors kgsim.go's isMn()/removeSpecialCharacters() diacritic pass
    exactly: NFD-decompose, drop non-spacing marks except the same 8
    Vietnamese tonal/diacritic codepoints that Go function explicitly
    keeps, NFC-recompose. Same exception list, same algorithm - this is
    the Go truth's own choice, not a Python reinterpretation of it."""
    decomposed = unicodedata.normalize("NFD", str(text))
    kept = "".join(
        ch for ch in decomposed if not (unicodedata.combining(ch) and ch not in _VIETNAMESE_KEEP_MARKS)
    )
    return unicodedata.normalize("NFC", kept)


GO_TRUTH_UNIVERSAL_CHARACTER_REPLACEMENTS = [
    ["‘", "'"], ["’", "'"],          # ' ' -> '
    ["“", "\""], ["”", "\""],        # " " -> "
    ["—", ", "], ["–", "-"],         # em dash -> spoken pause (comma); en dash -> -
    ["…", " "],                            # … -> nothing spoken (was ".", which left a stray period)
    [" ", " "],                            # nbsp -> space
    ["•", "*"],                            # bullet -> * (matches Go: the earlier &^*#@ strip below already ran)
    ["¼", "1/4"], ["½", "1/2"], ["¾", "3/4"],
    ["×", "x"], ["÷", "/"],
    ["ç", "c"],
    ["©", "(c)"], ["®", "(r)"], ["™", "(tm)"],
]

GO_TRUTH_STRIP_CHARS = "&^@"


def tidy_spoken_pause_commas(text):
    """After "—" -> ", ": no space before a comma, no comma right after other
    punctuation or at the very start, no doubled commas."""
    text = re.sub(r"\s+,", ",", text)
    text = re.sub(r",(\s*,)+", ",", text)
    text = re.sub(r"([.!?;:]),", r"\1", text)
    text = re.sub(r"^\s*,\s*", "", text)
    return text


def apply_universal_character_cleanup(text, scaffold=None):
    rules = cleanup_rules(scaffold)
    replacements = rules.get("universal_character_replacements") or GO_TRUTH_UNIVERSAL_CHARACTER_REPLACEMENTS
    cleaned = strip_diacritics_except_vietnamese(text)
    for source, target in replacements:
        cleaned = cleaned.replace(source, target)
    return cleaned


def flatten_for_robot_speech(text, scaffold=None):
    rules = cleanup_rules(scaffold)
    flattened = re.sub(r"\|\|\|[01C]\|\|\|", " ", str(text))
    invisible_class = codepoint_class(rules.get("invisible_space_codepoints", []))
    if invisible_class:
        flattened = re.sub(f"[{invisible_class}]", " ", flattened)
    flattened = re.sub(r"\{\{[^}]*\}\}", " ", flattened)
    flattened = flatten_math_for_speech(flattened)
    flattened = remove_configured_label_prefixes(flattened, rules.get("prompt_label_prefixes", []))
    flattened = remove_configured_label_prefixes(flattened, rules.get("spoken_label_prefixes", []))
    emoji_class = codepoint_class(rules.get("emoji_codepoint_ranges", []))
    if emoji_class:
        flattened = re.sub(f"[{emoji_class}]", " ", flattened)
    markdown_chars = str(rules.get("markdown_chars", "")) + GO_TRUTH_STRIP_CHARS
    if markdown_chars:
        flattened = re.sub(f"[{re.escape(markdown_chars)}]+", " ", flattened)
    flattened = apply_universal_character_cleanup(flattened, scaffold)
    flattened = tidy_spoken_pause_commas(flattened)
    for token in rules.get("ellipsis_tokens", []):
        flattened = flattened.replace(str(token), " ")
    flattened = clean_inline_emphasis_punctuation(flattened, scaffold)
    flattened = apply_pronunciation_safety(flattened)
    flattened = soften_trigger_phrase_punctuation(flattened, scaffold)
    flattened = re.sub(r"\s+", " ", flattened).strip()
    if not flattened:
        raise ValueError("empty flat robot speech is not allowed in live Section 1")
    return flattened


ANIMATION_MODE_WIRE_COMMAND = {
    "fire_and_forget": "playAnimationWI",
    "blocking": "playAnimation",
}


def wirepod_command_packet(action, flat_spoken, mode="fire_and_forget"):
    wire_command = ANIMATION_MODE_WIRE_COMMAND.get(mode, "playAnimationWI")
    return f"{{{{{wire_command}||{action}}}}}... {flat_spoken}"


def chunk_robot_speech(text, limit=ROBOT_SPEECH_CHUNK_LIMIT):
    words = str(text).split()
    chunks = []
    current = []
    current_len = 0
    for word in words:
        next_len = len(word) if not current else current_len + 1 + len(word)
        if current and next_len > limit:
            chunks.append(" ".join(current))
            current = [word]
            current_len = len(word)
            continue
        current.append(word)
        current_len = next_len
    if current:
        chunks.append(" ".join(current))
    return chunks or [text]


def wirepod_web_send_form(endpoint, params, timeout=30):
    url = WIREPOD_BASE_URL.rstrip("/") + endpoint + "?" + urllib.parse.urlencode(params)
    request = urllib.request.Request(
        url,
        data=b"",
        headers={"Content-Type": "application/x-www-form-urlencoded"},
        method="POST",
    )
    with urllib.request.urlopen(request, timeout=timeout) as response:
        body = response.read().decode("utf-8", errors="replace")
        return {"status": response.status, "body": body}


def speak_turn_via_page_voice(name, text):
    """A line with no robot to say it: Wire-Pod's one voice maker says it in name's page voice
    (/api-sdk/gopod_system_say, who=name) - the same voice files, file check and levelling as
    every other voice in GOPOD."""
    try:
        heard = wirepod_web_send_form("/api-sdk/gopod_system_say", {"who": name, "text": text}, timeout=120)
    except Exception as exc:  # noqa: BLE001 - a missed line must never stop the song.
        return {"engine": "wirepod_page_voice", "spoken_text": text, "spoken": False, "error": f"{type(exc).__name__}: {exc}"}
    return {"engine": "wirepod_page_voice", "spoken_text": text, "spoken": "heard" in str(heard), "result": heard}


def wirepod_get_text(path, timeout=10):
    url = WIREPOD_BASE_URL.rstrip("/") + path
    with urllib.request.urlopen(url, timeout=timeout) as response:
        return response.read().decode("utf-8", errors="replace")


def restart_wirepod_preflight(live):
    """The one shared Wire-Pod restart function - every caller (the songs, phcal, wpr) routes through this, no duplicated restart logic anywhere else."""
    if not live or not RESTART_WIREPOD_BEFORE_RUN:
        return {"enabled": False}

    print("PREFLIGHT: CHECK - is wire-pod already answering on :8080?")
    try:
        wirepod_get_text("/", timeout=2)
        already_healthy = True
    except Exception:
        already_healthy = False
    if already_healthy:
        print("PREFLIGHT: SKIPPED_HEALTHY - wire-pod already up, no restart fired")
        return {
            "enabled": True,
            "command": "wrp",
            "status": "SKIPPED_HEALTHY",
            "service_state": "active",
            "http_ready": True,
        }

    print("PREFLIGHT: CLEAR -> sudo systemctl reset-failed wire-pod.service")
    subprocess.run(["sudo", "systemctl", "reset-failed", "wire-pod.service"], check=False)


    print("PREFLIGHT: START -> sudo systemctl restart wire-pod")
    try:
        subprocess.run(["sudo", "systemctl", "restart", "wire-pod"], check=True)
    except subprocess.CalledProcessError as exc:
        raise RuntimeError(f"wire-pod restart preflight blocked: start_failed rc={exc.returncode}") from exc

    state = "unknown"
    for _ in range(10):
        time.sleep(1)
        active = subprocess.run(
            ["systemctl", "is-active", "wire-pod"],
            check=False,
            capture_output=True,
            text=True,
        )
        state = active.stdout.strip()
        if state == "active":
            break
    if state != "active":
        raise RuntimeError(f"wire-pod restart preflight blocked: service_state={state}")
    http_ready = False
    for _ in range(20):
        time.sleep(1)
        try:
            wirepod_get_text("/", timeout=2)
            http_ready = True
            break
        except Exception:
            continue
    if not http_ready:
        raise RuntimeError("wire-pod restart preflight blocked: http_not_ready")
    time.sleep(WIREPOD_POST_RESTART_SETTLE_SECONDS)
    print(f"PREFLIGHT: CONFIRM PASS - wire-pod {state}")
    return {
        "enabled": True,
        "command": "wrp",
        "status": "PASS",
        "service_state": state,
        "http_ready": http_ready,
        "post_restart_settle_seconds": WIREPOD_POST_RESTART_SETTLE_SECONDS,
    }


def start_wirepod_preflight(live):
    """md -> wps's own shared function, built as a near-exact mirror of restart_wirepod_preflight() above - same CHECK -> CLEAR -> START -> CONFIRM shape, same golden-rule reasoning (that function's own docstring), only two things differ: STEP 1's skip condition/message ("already running" instead of "already healthy, no restart fired") and STEP 3's actual systemctl verb (`start`, not `restart` - a bare start on an already-active unit is what wps is here to AVOID by checking first, not something this command itself needs to guard against, but checking first is still correct: skipping avoids the unnecessary reset-failed/mirror work on a service that's already fine)."""
    if not live or not RESTART_WIREPOD_BEFORE_RUN:
        return {"enabled": False}

    print("PREFLIGHT: CHECK - is wire-pod already answering on :8080?")
    try:
        wirepod_get_text("/", timeout=2)
        already_running = True
    except Exception:
        already_running = False
    if already_running:
        print("PREFLIGHT: SKIPPED_RUNNING - wire-pod already up, no start fired")
        return {
            "enabled": True,
            "command": "wps",
            "status": "SKIPPED_RUNNING",
            "service_state": "active",
            "http_ready": True,
        }

    print("PREFLIGHT: CLEAR -> sudo systemctl reset-failed wire-pod.service")
    subprocess.run(["sudo", "systemctl", "reset-failed", "wire-pod.service"], check=False)


    print("PREFLIGHT: START -> sudo systemctl start wire-pod")
    try:
        subprocess.run(["sudo", "systemctl", "start", "wire-pod"], check=True)
    except subprocess.CalledProcessError as exc:
        raise RuntimeError(f"wire-pod start preflight blocked: start_failed rc={exc.returncode}") from exc

    state = "unknown"
    for _ in range(10):
        time.sleep(1)
        active = subprocess.run(
            ["systemctl", "is-active", "wire-pod"],
            check=False,
            capture_output=True,
            text=True,
        )
        state = active.stdout.strip()
        if state == "active":
            break
    if state != "active":
        raise RuntimeError(f"wire-pod start preflight blocked: service_state={state}")
    http_ready = False
    for _ in range(20):
        time.sleep(1)
        try:
            wirepod_get_text("/", timeout=2)
            http_ready = True
            break
        except Exception:
            continue
    if not http_ready:
        raise RuntimeError("wire-pod start preflight blocked: http_not_ready")
    time.sleep(WIREPOD_POST_RESTART_SETTLE_SECONDS)
    print(f"PREFLIGHT: CONFIRM PASS - wire-pod {state}")
    return {
        "enabled": True,
        "command": "wps",
        "status": "PASS",
        "service_state": state,
        "http_ready": http_ready,
        "post_restart_settle_seconds": WIREPOD_POST_RESTART_SETTLE_SECONDS,
    }


class Robots:
    def __init__(self, live, scaffold=None, voice_destination="robot", bare_capture=False, console_rich_display=None, console_timestamps=False):
        self.live = live
        self.scaffold = scaffold or load_song_speech_rules()
        self.voice_destination = voice_destination
        self.bare_capture = bare_capture
        if console_rich_display is None:
            console_rich_display = os.getenv("GOPOD_CONSOLE_RICH_DISPLAY", "1") != "0"
        self.console_rich_display = console_rich_display
        self.console_timestamps = console_timestamps
        self._last_event_wall_time = None

    def timing_prefix(self):
        """Public so a caller's own script (e.g. run_songs_runner_001.py's
        main loop) can prefix its own print() calls with the same shared clock -
        one running elapsed-time trail across both files' terminal output, not
        two independent clocks. No-op string when console_timestamps is off."""
        if not self.console_timestamps:
            return ""
        now = time.time()
        clock = time.strftime("%H:%M:%S", time.localtime(now)) + f".{int(now % 1 * 1000):03d}"
        if self._last_event_wall_time is None:
            self._last_event_wall_time = now
            return f"[{clock} +0.000s] "
        delta = now - self._last_event_wall_time
        self._last_event_wall_time = now
        return f"[{clock} +{delta:.3f}s] "

    def connect(self):
        if not self.live:
            print("DRY: live speech gate is off.")
            return
        wirepod_route_line = f"LIVE: Wire-Pod ESN routing enabled: {WIREPOD_BASE_URL}"
        brobot_1_esn_line = f"LIVE: Brobot 1 ESN: {BROBOT_1_SERIAL}"
        brobot_2_esn_line = f"LIVE: Brobot 2 ESN: {BROBOT_2_SERIAL}"
        print(wirepod_route_line)
        print(brobot_1_esn_line)
        print(brobot_2_esn_line)

    def speaker_visual_cue(self, serial):
        cue = self.scaffold.get("speaker_visual_cue", {})
        if not cue.get("enabled"):
            return {"enabled": False}
        endpoint = cue.get("endpoint", "/api-sdk/move_lift")
        axis = MOVEMENT_ENDPOINT_AXIS.get(endpoint, "unknown")
        resolve_movement_axis(axis, self.scaffold, required_for="speaker_visual_cue")
        sequence = cue.get("sequence", [])
        validate_movement_sequence_ends_at_zero(sequence)
        results = []
        for step in sequence:
            if not isinstance(step, dict):
                continue
            speed = str(step.get("speed", 0))
            hold_seconds = float(step.get("hold_seconds", 0))
            result = wirepod_web_send_form(endpoint, {"speed": speed, "serial": serial}, timeout=5)
            results.append(
                {
                    "axis": axis,
                    "speed": speed,
                    "hold_seconds": hold_seconds,
                    "hold_seconds_is_asserted_not_measured": True,
                    "explicit_zero": float(speed) == 0,
                    "serial": serial,
                    "status": result.get("status"),
                    "body": result.get("body", ""),
                }
            )
            time.sleep(hold_seconds)
        return {"enabled": True, "endpoint": endpoint, "axis": axis, "results": results}

    def say(self, name, robot_safe_line, display_text="", display_role="", suppress_assume_release=False):
        animation_mode = self.scaffold.get("animation_mode", "fire_and_forget")
        resolve_animation_mode(animation_mode, self.scaffold)
        action, raw_spoken = split_robot_safe_line(robot_safe_line, self.scaffold)
        spoken = flatten_for_robot_speech(raw_spoken, self.scaffold)
        speech_chunks = chunk_robot_speech(spoken)
        wirepod_chunks = [wirepod_command_packet(action, chunk, animation_mode) for chunk in speech_chunks]
        if self.console_rich_display and display_text:
            console_line = display_text
        elif self.console_rich_display:
            console_line = raw_spoken
        elif self.bare_capture:
            console_line = raw_spoken
        else:
            console_line = robot_safe_line
        print(f"{self.timing_prefix()}{name}: {console_line}")
        channels_used = describe_channels_used(display_text)
        serial = BROBOT_1_SERIAL if name == "Brobot 1" else BROBOT_2_SERIAL
        prelude = {
            "serial": serial,
            "speech_text": spoken,
            "raw_speech_text": raw_spoken,
            "speech_chunks": speech_chunks,
            "display_text": display_text,
            "animation_action": action,
            "wirepod_text": wirepod_chunks[0],
            "wirepod_chunks": wirepod_chunks,
            "channels_used": channels_used,
            "chunk_results": [],
            "assume": None,
            "speaker_visual_cue": None,
            "say": None,
            "release": None,
        }

        if self.voice_destination == "off":
            return {**prelude, "spoken": False, "mode": "off"}

        if self.voice_destination == "monitor" or (BROBOTS_SOLO and name == "Brobot 2" and self.voice_destination == "robot"):
            result = {**prelude, "mode": "page_voice"}
            all_spoken = True
            for chunk in speech_chunks:
                spoken_result = speak_turn_via_page_voice(name, chunk)
                result["chunk_results"].append(spoken_result)
                if not spoken_result.get("spoken"):
                    all_spoken = False
                    break
            result["say"] = result["chunk_results"][-1] if result["chunk_results"] else None
            result["spoken"] = all_spoken
            return result

        turn_engine = self.scaffold.get("turn_voice_engine", "robot_tts")
        resolve_voice_engine(turn_engine, self.scaffold, required_for="song_turns")
        if not self.live:
            return {**prelude, "spoken": False, "mode": "dry"}
        result = {**prelude, "spoken": False, "mode": "wirepod"}
        try:
            if suppress_assume_release:
                result["assume"] = {"suppressed": True}
            else:
                assume = wirepod_web_send_form("/api-sdk/assume_behavior_control", {"priority": "high", "serial": serial}, timeout=10)
                result["assume"] = assume
                time.sleep(0.25)
            all_spoken = True
            for index, wirepod_text in enumerate(wirepod_chunks):
                say = wirepod_web_send_form(
                    "/api-sdk/say_text",
                    {
                        "text": wirepod_text,
                        "serial": serial,
                        "display_role": display_role or name,
                        "display_text": display_text if index == 0 else "",
                        **({"sentence_highlight": "1"} if getattr(self, "sentence_highlight", False) else {}),
                        **({"piece_offset": str(self.piece_offset)} if getattr(self, "piece_offset", None) is not None else {}),
                    },
                    timeout=90,
                )
                result["chunk_results"].append(say)
                if say["status"] != 200 or say["body"].strip() != "success":
                    all_spoken = False
                    break
            result["say"] = result["chunk_results"][-1] if result["chunk_results"] else {}
            result["spoken"] = all_spoken
            return result
        except Exception as exc:
            result["error"] = repr(exc)
            print(f"{self.timing_prefix()}{name} Wire-Pod ERROR: {exc!r}")
            return result
        finally:
            if suppress_assume_release:
                result["release"] = {"suppressed": True}
                print(f"{self.timing_prefix()}{name} Wire-Pod: say={(result.get('say') or {}).get('body', '').strip()} (assume/release held by caller)")
            else:
                try:
                    release = wirepod_web_send_form("/api-sdk/release_behavior_control", {"serial": serial}, timeout=10)
                    result["release"] = release
                    print(
                        f"{self.timing_prefix()}{name} Wire-Pod: "
                        f"assume={(result.get('assume') or {}).get('body', '').strip()} "
                        f"say={(result.get('say') or {}).get('body', '').strip()} "
                        f"release={release['body'].strip()}"
                    )
                except Exception as exc:
                    result["release_error"] = repr(exc)
                    print(f"{self.timing_prefix()}{name} Wire-Pod release ERROR: {exc!r}")

    def close(self):
        return


