"""test_uses.py - the repo files a slow test used when it last passed, and whether any of them changed.

  record <trace> <out> <code> <repo>  from a strace of one test: every repo file or folder it opened,
                                      looked at or found missing, with its content now
  fresh <record> <code>               exit 0 when the code is the same and every file in the record is
                                      as it was (same content, same folder names, still missing)

Only what git tracks counts - the files the test stamps fingerprint (deploy_stamps.sh): a file is its
content (sha256), a folder the names of the tracked files and folders in it, a missing file stays
missing. Files git ignores (backups, caches, run output) are not used files. The code is
deploy_stamps.sh's code fingerprint: other code, the test runs.
"""
import hashlib, os, re, subprocess, sys

CALL = re.compile(r'^\d+ (?:openat|open|newfstatat|statx|execve)\((?:(?:AT_FDCWD|\d+)<([^>]*)>, )?"((?:[^"\\]|\\.)*)"')


class Tracked:
    def __init__(self, root):
        self.root = os.path.realpath(root)
        out = subprocess.run(["git", "-C", self.root, "ls-files", "-z"], capture_output=True, check=True).stdout
        self.files = set(out.decode(errors="replace").split("\0")) - {""}
        self.kids = {}
        for f in self.files:
            parts = f.split("/")
            for i in range(len(parts)):
                self.kids.setdefault("/".join(parts[:i]), set()).add(parts[i])

    def rel(self, path):
        if path == self.root:
            return ""
        return path[len(self.root) + 1:] if path.startswith(self.root + "/") else None

    def ignored(self, rel):
        return subprocess.run(["git", "-C", self.root, "check-ignore", "-q", "--", rel]).returncode == 0

    def state(self, rel):
        if rel in self.kids:
            return "D " + hashlib.sha256("\n".join(sorted(self.kids[rel])).encode()).hexdigest()
        p = os.path.join(self.root, rel)
        if rel in self.files and os.path.isfile(p):
            h = hashlib.sha256()
            with open(p, "rb") as f:
                for block in iter(lambda: f.read(1 << 20), b""):
                    h.update(block)
            return "F " + h.hexdigest()
        return "A -"

    def lines(self, rels):
        return sorted(self.state(r) + " " + r for r in rels)


def record(trace, out, code, root):
    repo = Tracked(root)
    rels, missing = set(), set()
    with open(trace, errors="replace") as f:
        for line in f:
            m = CALL.match(line)
            if not m:
                continue
            base, name = m.group(1), m.group(2)
            if "\\" in name:  # a name strace had to escape: not a GOPOD file
                continue
            r = repo.rel(os.path.normpath(name if name.startswith("/") or not base else os.path.join(base, name)))
            if r is None:
                continue
            if r in repo.files or r in repo.kids:
                rels.add(r)
            elif not os.path.exists(os.path.join(repo.root, r)):
                missing.add(r)
    rels |= {r for r in missing if not repo.ignored(r)}  # looked for and not there: appearing counts
    with open(out + ".new", "w") as f:
        f.write("CODE " + code + "\nROOT " + repo.root + "\n" + "".join(l + "\n" for l in repo.lines(rels)))
    os.replace(out + ".new", out)
    return len(rels)


def fresh(rec, code):
    try:
        with open(rec) as f:
            got = f.read().splitlines()
    except OSError:
        return False
    if len(got) < 2 or got[0] != "CODE " + code or not got[1].startswith("ROOT "):
        return False
    repo = Tracked(got[1][5:])
    return repo.lines(l.split(" ", 2)[2] for l in got[2:]) == got[2:]


if __name__ == "__main__":
    if sys.argv[1:2] == ["record"] and len(sys.argv) == 6:
        print(record(*sys.argv[2:6]))
    elif sys.argv[1:2] == ["fresh"] and len(sys.argv) == 4:
        sys.exit(0 if fresh(sys.argv[2], sys.argv[3]) else 1)
    else:
        sys.exit("usage: record <trace> <out> <code> <repo> | fresh <record> <code>")
