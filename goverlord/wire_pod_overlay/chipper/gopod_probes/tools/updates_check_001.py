#!/usr/bin/env python3
"""goupdates: every part of GOPOD checked for updates, all reported, then each update asked y/n and done.

  updates_check_001.py           check, report, ask
  updates_check_001.py --look    check and report only

Found from what's here, not a list: every git copy in the home folder (its GitHub home, new commits, whether
they're more than words - docs, licences - and its latest release); GOPOD itself; pycozmo on each Cozmo box;
the blocks page's Blockly; Kokoro (the voices); Ollama and its models; GOPOD's SearXNG; the Coral Edge TPU;
WireOS on each Brobot. GitHub is read through gh (signed in); nothing private is sent."""
import hashlib
import json
import os
import re
import shlex
import subprocess
import sys
import urllib.request
from pathlib import Path

HOME = Path.home()
GOPOD_DIR = HOME / "crushn8r_git" / "GOPOD"
WIREPOD = Path(os.environ.get("WIREPOD_DIR", HOME / "wire-pod"))
ALIASES = HOME / ".gopod_alias_lib" / "brobots.sh"
BLOCKLY = GOPOD_DIR / "goverlord/wire_pod_overlay/chipper/webroot/gopod_blocks/blockly/blockly.min.js"
SEARXNG_RUN = GOPOD_DIR / "goverlord/wire_pod_overlay/searxng/run_gopod_searxng.sh"
WORDS = re.compile(r"(\.(md|txt|rst)$|(^|/)(LICEN[CS]E|NOTICE|AUTHORS|CONTRIBUTING)[^/]*$|(^|/)(docs?|\.github)/)", re.I)


def sh(cmd, timeout=60, **kw):
    """A command's output ("" when it fails or takes too long)."""
    try:
        out = subprocess.run(cmd, capture_output=True, text=True, timeout=timeout, shell=isinstance(cmd, str), **kw)
        return out.stdout.strip() if out.returncode == 0 else ""
    except (OSError, subprocess.TimeoutExpired):
        return ""


def ok(cmd, timeout=900):
    """True when the command worked."""
    try:
        return subprocess.run(cmd, capture_output=True, timeout=timeout).returncode == 0
    except (OSError, subprocess.TimeoutExpired):
        return False


def shown(cmd, timeout=1800):
    """True when the command worked; its progress shows as it goes."""
    try:
        return subprocess.run(cmd, timeout=timeout).returncode == 0
    except (OSError, subprocess.TimeoutExpired):
        return False


def gh(path):
    text = sh(["gh", "api", path], timeout=60)
    try:
        return json.loads(text) if text else None
    except ValueError:
        return None


def web_json(url, headers=None):
    try:
        with urllib.request.urlopen(urllib.request.Request(url, headers=headers or {"User-Agent": "gopod-updates"}), timeout=20) as r:
            return json.loads(r.read())
    except (OSError, ValueError):
        return None


def aliases(code):
    """Run bash with GOPOD's aliases loaded (the robots' addresses come from there, never written here)."""
    return sh(["bash", "-c", f"source {shlex.quote(str(ALIASES))} >/dev/null 2>&1; {code}"], timeout=40)


def newer(a, b):
    """True when version b is newer than version a (numbers compared part by part)."""
    num = lambda v: [int(x) for x in re.findall(r"\d+", v or "")]
    return num(b) > num(a)


found = []  # each: {"part", "yours", "there", "news" (one line), "update" (a function) or None, "why" when none}


def add(part, yours, there, news, update=None, why=""):
    found.append({"part": part, "yours": yours, "there": there, "news": news, "update": update, "why": why})


def git_copies():
    """Every git copy in the home folder, up to four folders deep (hidden folders, GOPOD itself and the parts
    inside another copy left out)."""
    seen = set()
    for git in sorted(g for depth in range(1, 5) for g in HOME.glob("*/" * depth + ".git")):
        d = git.parent
        if any(p.startswith(".") for p in d.relative_to(HOME).parts) or d == GOPOD_DIR or d.resolve() in seen:
            continue
        if any((up / ".git").exists() for up in d.parents if up != HOME and HOME in up.parents):
            continue  # inside another copy (its own parts): that copy is the one checked
        seen.add(d.resolve())
        yield d


def check_git(d):
    url = sh(["git", "-C", str(d), "remote", "get-url", "origin"])
    m = re.search(r"github\.com[:/]([^/]+/[^/.]+?)(\.git)?$", url)
    name = d.relative_to(HOME)
    if not m:
        return add(f"{name}", "-", "-", "not a GitHub copy - not checked")
    gh_name = m.group(1)
    sha = sh(["git", "-C", str(d), "rev-parse", "HEAD"])
    date = sh(["git", "-C", str(d), "log", "-1", "--format=%cs"])
    info = gh(f"repos/{gh_name}") or {}
    branch = info.get("default_branch", "")
    cmp = gh(f"repos/{gh_name}/compare/{sha}...{branch}") if branch else None
    rel = gh(f"repos/{gh_name}/releases/latest") or {}
    release = f"release {rel.get('tag_name')} ({rel.get('published_at', '')[:10]})" if rel.get("tag_name") else "no releases"
    if cmp is None:
        return add(f"{gh_name} ({name})", date, release, "GitHub didn't answer the compare - not checked")
    ahead = cmp.get("ahead_by", 0)
    files = [f["filename"] for f in cmp.get("files", [])]
    code = [f for f in files if not WORDS.search(f)]
    if not ahead:
        return add(f"{gh_name} ({name})", date, release, "nothing new")
    newest = (cmp.get("commits") or [{}])[-1].get("commit", {}).get("committer", {}).get("date", "")[:10]
    if not code:
        return add(f"{gh_name} ({name})", date, release, f"{ahead} new commit(s), words only (docs, licences) - nothing that matters")
    news = f"{ahead} new commit(s), newest {newest}, {len(code)} code file(s) changed"
    on = sh(["git", "-C", str(d), "branch", "--show-current"])
    dirty = sh(["git", "-C", str(d), "status", "--porcelain", "--untracked-files=no"])
    if d == WIREPOD:
        overlay = set(sh(["git", "-C", str(GOPOD_DIR), "ls-files", "goverlord/wire_pod_overlay/chipper"]).split("\n"))
        mine = sorted(f for f in code if "goverlord/wire_pod_overlay/" + f in overlay)
        news += f"; {len(mine)} of them are files GOPOD keeps its own copy of ({', '.join(Path(f).name for f in mine[:6])}{'...' if len(mine) > 6 else ''}) - their changes stay hidden until Claude merges them in" if mine else ""
        return add(f"{gh_name} (Wire-Pod)", date, release, news, (lambda: update_wirepod(sha, branch)) if on == branch and not dirty else None,
                   "" if on == branch and not dirty else "it has changes of its own - left")
    if on != branch:
        return add(f"{gh_name} ({name})", date, release, news, None, f"on your own branch ({on}) - left; bringing GitHub's in is a Claude job")
    if dirty:
        return add(f"{gh_name} ({name})", date, release, news, None, "it has changes of its own - left")
    return add(f"{gh_name} ({name})", date, release, news, lambda: say_done(shown(["git", "-C", str(d), "pull", "--ff-only", "--progress"])))


def say_done(ok):
    print("  done" if ok else "  not done")


def update_wirepod(old, branch):
    """Wire-Pod from GitHub, then GOPOD built and tested on it (gofinish's deploy); if that fails, put back."""
    if not shown(["git", "-C", str(WIREPOD), "pull", "--ff-only", "--progress", "origin", branch]) or sh(["git", "-C", str(WIREPOD), "rev-parse", "HEAD"]) == old:
        return print("  not pulled")
    print("  pulled - GOPOD is built and tested on it now (this takes a while)...")
    built = subprocess.run(["bash", str(GOPOD_DIR / "goverlord/wire_pod_overlay/deploy_overlay_build.sh")], cwd=GOPOD_DIR).returncode == 0
    if built:
        return print("  done - restart Wire-Pod (wpr) when ready")
    subprocess.run(["git", "-C", str(WIREPOD), "reset", "-q", "--hard", old])
    print("  GOPOD didn't build or pass its tests on the new Wire-Pod - Wire-Pod put back as it was; bringing it in is a Claude job")


def check_gopod():
    sh(["git", "-C", str(GOPOD_DIR), "fetch", "-q"], timeout=120)
    behind = sh(["git", "-C", str(GOPOD_DIR), "rev-list", "--count", "HEAD..@{u}"])
    if behind and behind != "0":
        add("GOPOD", "this Jetson", "GitHub", f"{behind} new commit(s) waiting", lambda: subprocess.run(["bash", str(HOME / ".gopod_alias_lib/gofinish.sh")]))
    else:
        add("GOPOD", "this Jetson", "GitHub", "nothing new")


def ssh_machines():
    """The other machines in ~/.ssh/config (its Host names, GitHub's left out)."""
    try:
        lines = (HOME / ".ssh/config").read_text().splitlines()
    except OSError:
        return []
    return [w for l in lines if l.strip().lower().startswith("host ") for w in l.split()[1:]
            if "*" not in w and "github" not in w.lower()]


# On another machine: its GOPOD copy (~/GOPOD or ~/crushn8r_git/GOPOD), how far behind GitHub, and whether its
# own changes are only gopod_paths.sh's folder names (then an update puts them back after the pull).
OTHER_LOOK = r"""for d in ~/GOPOD ~/crushn8r_git/GOPOD; do [ -f $d/goverlord/gopod_paths.sh ] && break; d=; done
[ -n "$d" ] || { echo none; exit; }
cd $d; git fetch -q 2>/dev/null; b=$(git rev-list --count HEAD..@{u} 2>/dev/null)
other=$(git diff | grep '^[-+]' | grep -v '^[-+][-+]' | grep -vc "$HOME\|/home/goverlord\|GOPOD")
echo "$d ${b:-?} $other" """
OTHER_UPDATE = "cd {d} && git checkout -- . && git pull -q --ff-only && bash goverlord/gopod_paths.sh --apply | tail -1"


def check_other_machines():
    for m in ssh_machines():
        out = sh(["ssh", "-n", "-o", "ConnectTimeout=6", "-o", "BatchMode=yes", m, OTHER_LOOK], timeout=90)
        if not out or out == "none":
            continue  # not reached, or no GOPOD copy there (a Cozmo box)
        d, behind, other = (out.split() + ["", "", ""])[:3]
        part = f"GOPOD on {m}"
        if behind in ("0", ""):
            add(part, "its copy", "GitHub", "nothing new")
        elif other != "0":
            add(part, "its copy", "GitHub", f"{behind} new commit(s) - it has changes of its own besides the folder names, left")
        else:
            add(part, "its copy", "GitHub", f"{behind} new commit(s) waiting",
                lambda m=m, d=d: say_done(shown(["ssh", "-n", m, OTHER_UPDATE.format(d=d)])))


def uses(pattern, files):
    """Every dotted name GOPOD's own code uses from a library (Blockly.X.Y, pycozmo.X.Y) - read from the files."""
    found = set()
    for f in files:
        found |= set(re.findall(pattern, f.read_text(errors="replace")))
    return sorted(found)


COZMO_CODE = Path(__file__).resolve().parent / "cozmos"
PYCOZMO_CHECK = ("import importlib, sys, pycozmo\nmissing = []\nfor name in sys.argv[1:]:\n"
                 "    o = pycozmo\n    for part in name.split('.')[1:]:\n"
                 "        try: o = getattr(o, part)\n"
                 "        except AttributeError:\n"
                 "            try: o = importlib.import_module(o.__name__ + '.' + part)\n"
                 "            except Exception: missing.append(name); break\n"
                 "print(' '.join(missing) or 'ALL_THERE')")


def pycozmo_fits(ssh):
    """GOPOD's Cozmo code still finds everything it uses in the pycozmo on the box."""
    names = uses(r"pycozmo(?:\.[A-Za-z_]\w*)+", COZMO_CODE.glob("*.py"))
    answer = sh(ssh + ["python3 -c " + shlex.quote(PYCOZMO_CHECK) + " " + " ".join(names)], timeout=60)
    if answer != "ALL_THERE":
        print("  GOPOD's Cozmo code misses in it: " + (answer or "pycozmo didn't load"))
    return answer == "ALL_THERE"


def update_pycozmo(ssh, mine, latest):
    """The newer pycozmo, kept only if GOPOD's Cozmo code still finds all it uses; else back to the old one."""
    pip = "python3 -m pip install -q --break-system-packages pycozmo=="
    if not ok(ssh + [pip + latest], 600):
        return say_done(False)
    if pycozmo_fits(ssh):
        return say_done(True)
    print("  put back pycozmo " + mine + (" - done" if ok(ssh + [pip + mine], 600) else " - didn't work, ask Claude"))


def check_pycozmo():
    latest = (web_json("https://pypi.org/pypi/pycozmo/json") or {}).get("info", {}).get("version", "")
    for n in (1, 2):
        host = aliases(f"_cozmo_host {n}")
        opts = aliases("echo $_cozmo_ssh_opts")
        if not host:
            add(f"pycozmo on Cozmo {n}", "-", latest, "the Cozmo box isn't set up here - not checked")
            continue
        ssh = ["ssh", "-n", *shlex.split(opts), host]
        mine = sh(ssh + ["python3 -c 'import pycozmo; print(pycozmo.__version__)'"], timeout=30)
        if not mine:
            add(f"pycozmo on Cozmo {n}", "-", latest, "the Cozmo box didn't answer - not checked")
        elif newer(mine, latest):
            add(f"pycozmo on Cozmo {n}", mine, latest, "newer pycozmo out - try the Cozmos after",
                lambda s=ssh, m=mine, v=latest: update_pycozmo(s, m, v))
        else:
            add(f"pycozmo on Cozmo {n}", mine, latest, "up to date")


BLOCKLY_CHECK = """
const vm = require("vm"), fs = require("fs");
const c = {}; c.window = c; c.self = c; c.globalThis = c; c.document = {}; c.navigator = {userAgent: ""};
vm.createContext(c);
vm.runInContext(fs.readFileSync(process.argv[1], "utf8"), c);
const missing = process.argv.slice(2).filter(n => {
  let o = c; for (const p of n.split(".")) { if (o == null || !(p in Object(o))) return true; o = o[p]; } return false; });
console.log(missing.join(" ") || "ALL_THERE");
"""


def blockly_fits(data):
    """The new Blockly still has everything the blocks page uses (its own .js files and page), loaded headless in node."""
    page = BLOCKLY.parents[1]
    names = [n for n in uses(r"Blockly(?:\.[A-Za-z_]\w*)+", [*page.glob("*.js"), *page.glob("*.html")])
             if n.split(".")[1] not in ("Blocks",) or n.count(".") == 1]  # the page's own blocks are its, not Blockly's
    tmp = Path(os.environ.get("TMPDIR", "/tmp")) / "gopod_blockly_new.min.js"
    tmp.write_bytes(data)
    try:
        answer = sh(["node", "-e", BLOCKLY_CHECK, str(tmp), *names], timeout=60)
    finally:
        tmp.unlink(missing_ok=True)
    if answer != "ALL_THERE":
        print("  the blocks page misses in it: " + (answer or "it didn't load"))
    return answer == "ALL_THERE"


def check_blockly():
    text = BLOCKLY.read_text(errors="replace") if BLOCKLY.is_file() else ""
    mine = (re.search(r'VERSION="([\d.]+)"', text) or [None, ""])[1]
    latest = (web_json("https://registry.npmjs.org/blockly/latest") or {}).get("version", "")
    if not newer(mine, latest):
        return add("Blockly (the blocks page)", mine, latest, "up to date")

    def update():
        try:
            with urllib.request.urlopen(f"https://unpkg.com/blockly@{latest}/blockly.min.js", timeout=60) as r:
                data = r.read()
        except OSError:
            return print("  not downloaded")
        if f'VERSION="{latest}"'.encode() not in data:
            return print("  the download isn't Blockly " + latest + " - left")
        if not blockly_fits(data):
            return print("  the blocks page uses something Blockly " + latest + " doesn't have - left as it is")
        BLOCKLY.write_bytes(data)
        rel = str(BLOCKLY.relative_to(GOPOD_DIR))
        ok = all(subprocess.run(c, cwd=GOPOD_DIR).returncode == 0 for c in (["git", "add", rel], ["git", "commit", "-q", "-m", f"Blockly {latest} for the blocks page"], ["git", "push", "-q"]))
        print("  done - open the blocks page to check it" if ok else "  written, not pushed - ask Claude")
    add("Blockly (the blocks page)", mine, latest, "newer Blockly out", update)


def check_kokoro():
    for pip in sorted(HOME.glob("gopod_tts/engines/*/venv/bin/pip")):
        mine = (re.search(r"^Version: (.+)$", sh([str(pip), "show", "kokoro"]), re.M) or [None, ""])[1]
        if not mine:
            continue
        latest = (web_json("https://pypi.org/pypi/kokoro/json") or {}).get("info", {}).get("version", "")
        if newer(mine, latest):
            add(f"Kokoro ({pip.parents[2].name})", mine, latest, "newer Kokoro out - listen to the voices after",
                lambda p=pip: say_done(ok([str(p), "install", "-q", "-U", "kokoro", "misaki"], 900)))
        else:
            add(f"Kokoro ({pip.parents[2].name})", mine, latest, "up to date")


def check_ollama():
    mine = (re.search(r"([\d.]+)", sh(["ollama", "--version"])) or [None, ""])[1]
    if not mine:
        return
    latest = ((gh("repos/ollama/ollama/releases/latest") or {}).get("tag_name") or "").lstrip("v")
    if newer(mine, latest):
        add("Ollama", mine, latest, "newer Ollama out (it asks for your sudo password)",
            lambda: subprocess.run("curl -fsSL https://ollama.com/install.sh | sh", shell=True))
    else:
        add("Ollama", mine, latest, "up to date")
    for line in sh(["ollama", "list"]).split("\n")[1:]:
        if not line.strip():
            continue
        model, mid = line.split()[:2]
        name, _, tag = model.partition(":")
        if name.startswith("hf.co/"):
            add(f"model {model}", mid, "-", "from Hugging Face - not checked")
            continue
        path = name if "/" in name else "library/" + name
        try:
            req = urllib.request.Request(f"https://registry.ollama.ai/v2/{path}/manifests/{tag or 'latest'}",
                                         headers={"Accept": "application/vnd.docker.distribution.manifest.v2+json"})
            with urllib.request.urlopen(req, timeout=20) as r:
                there = hashlib.sha256(r.read()).hexdigest()[:12]
        except OSError:
            add(f"model {model}", mid, "-", "not in Ollama's library (made here) - not checked")
            continue
        if there == mid:
            add(f"model {model}", mid, there, "up to date")
        else:
            add(f"model {model}", mid, there, "a newer copy in Ollama's library",
                lambda m=model: say_done(subprocess.run(["ollama", "pull", m]).returncode == 0))


def check_searxng():
    image = sh(["docker", "inspect", "gopod-searxng", "--format", "{{.Config.Image}}"])
    if not image:
        return
    mine = image.partition(":")[2]
    tags = web_json("https://hub.docker.com/v2/repositories/searxng/searxng/tags?page_size=10&ordering=last_updated") or {}
    latest = next((t["name"] for t in tags.get("results", []) if re.match(r"\d{4}\.\d+\.\d+-", t["name"])), "")
    if latest and newer(mine, latest):
        add("SearXNG (system-search)", mine, latest, "newer SearXNG out",
            lambda: say_done(subprocess.run(["bash", str(SEARXNG_RUN)], env={**os.environ, "GOPOD_SEARXNG_IMAGE": "searxng/searxng:" + latest}).returncode == 0))
    else:
        add("SearXNG (system-search)", mine, latest or "-", "up to date")


def check_edgetpu():
    mine = sh("dpkg-query -W -f '${Version}' 'libedgetpu1-*' 2>/dev/null | head -1")
    if not mine:
        return
    latest = ((gh("repos/google-coral/libedgetpu/releases/latest") or {}).get("tag_name") or "")
    add("Coral Edge TPU", mine, latest or "-", "a newer release (a system install - ask Claude)" if newer(mine, latest) else "up to date")


def check_wireos():
    rel = gh("repos/os-vector/wire-os/releases/latest") or {}
    latest = rel.get("tag_name", "")
    for n in (1, 2):
        mine = aliases(f'ip="$(_gopod_robot_ip {n})"; [ -n "$ip" ] && _gopod_robot_ssh "$ip" "cat /etc/os-version"')
        if not mine:
            add(f"WireOS on Brobot {n}", "-", latest, "Brobot didn't answer - not checked")
        elif newer(mine, latest):
            add(f"WireOS on Brobot {n}", mine, latest, "a newer WireOS release (yours is your own build - an OTA is a Claude job)")
        else:
            add(f"WireOS on Brobot {n}", mine, latest, "nothing newer - yours is your own build, newer than the release")


def main():
    look = "--look" in sys.argv
    print("Checking every part of GOPOD for updates...")
    for step in (check_gopod, check_other_machines, lambda: [check_git(d) for d in git_copies()], check_pycozmo, check_blockly,
                 check_kokoro, check_ollama, check_searxng, check_edgetpu, check_wireos):
        step()
    width = max(len(f["part"]) for f in found)
    print()
    for f in found:
        mark = "UPDATE" if f["update"] else "      "
        print(f"{mark}  {f['part']:<{width}}  yours {f['yours']:<12}  {f['news']}{' - ' + f['why'] if f['why'] else ''}")
    ups = [f for f in found if f["update"]]
    print(f"\n{len(ups)} update(s) to put on.")
    if look or not ups:
        return 0
    for f in ups:
        try:
            yes = input(f"Update {f['part']} ({f['yours']} -> {f['there']})? [y/N] ").strip().lower() == "y"
        except EOFError:
            return 0
        if yes:
            f["update"]()
    return 0


if __name__ == "__main__":
    sys.exit(main())

# ## EOF
