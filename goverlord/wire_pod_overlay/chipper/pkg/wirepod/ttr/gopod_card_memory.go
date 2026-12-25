// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_card_memory.go
package wirepod_ttr

import (
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// The card memory: a card (or root doc) is read from disk the first time it's needed and kept;
// after that only its size and change time are checked, and it's read again only when the file
// changed. A file changed in the last gopodCardFreshWindow is always read fresh (the disk's clock
// is coarse, so two quick same-size edits could look alike). Folders are still listed every time,
// so a new card shows up on the next question.

const gopodCardFreshWindow = 2 * time.Second

type gopodCardKept struct {
	size  int64
	mod   int64
	data  []byte
	cards []gopodTopicDocCard // a root doc's game cards, once found
	found bool
}

var gopodCardMemory sync.Map // path -> *gopodCardKept

// gopodCardStill: the kept copy of path, if the file is unchanged since it was read.
func gopodCardStill(path string) (*gopodCardKept, os.FileInfo, error) {
	fi, err := os.Stat(path)
	if err != nil {
		gopodCardMemory.Delete(path)
		return nil, nil, err
	}
	if time.Since(fi.ModTime()) < gopodCardFreshWindow {
		return nil, fi, nil
	}
	if v, ok := gopodCardMemory.Load(path); ok {
		k := v.(*gopodCardKept)
		if k.size == fi.Size() && k.mod == fi.ModTime().UnixNano() {
			return k, fi, nil
		}
	}
	return nil, fi, nil
}

// gopodCardRead: a card file's bytes, from memory when unchanged. The bytes are shared: callers
// only read them.
func gopodCardRead(path string) ([]byte, error) {
	k, fi, err := gopodCardStill(path)
	if err != nil {
		return nil, err
	}
	if k != nil {
		return k.data, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	gopodCardMemory.Store(path, &gopodCardKept{size: fi.Size(), mod: fi.ModTime().UnixNano(), data: data})
	return data, nil
}

// gopodCardDocCards: a root doc's game cards, found once per change of the doc.
func gopodCardDocCards(path string, find func([]byte) []gopodTopicDocCard) []gopodTopicDocCard {
	k, fi, err := gopodCardStill(path)
	if err != nil {
		return nil
	}
	if k != nil && k.found {
		return append([]gopodTopicDocCard(nil), k.cards...)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	cards := find(data)
	gopodCardMemory.Store(path, &gopodCardKept{size: fi.Size(), mod: fi.ModTime().UnixNano(), data: data, cards: cards, found: true})
	return append([]gopodTopicDocCard(nil), cards...)
}

// The card folders' change signal: Linux notes every change to a watched folder (a card written,
// added, removed or renamed) the moment it happens; one quick look at that note per question says
// whether anything changed since the last read. With no signal (it couldn't start), nothing is
// kept and every question reads the folders, as before.

type gopodCardWatch struct {
	fd   int
	dirs map[int32]string
	gen  uint64
}

var gopodCardWatches = struct {
	sync.Mutex
	roots map[string]*gopodCardWatch
}{roots: map[string]*gopodCardWatch{}}

const gopodCardWatchMask = syscall.IN_MODIFY | syscall.IN_ATTRIB | syscall.IN_CLOSE_WRITE | syscall.IN_CREATE |
	syscall.IN_DELETE | syscall.IN_MOVED_FROM | syscall.IN_MOVED_TO | syscall.IN_DELETE_SELF | syscall.IN_MOVE_SELF

// gopodCardPulse: root's change count - it goes up with every change under root. ok false: no
// signal for root.
func gopodCardPulse(root string) (uint64, bool) {
	gopodCardWatches.Lock()
	defer gopodCardWatches.Unlock()
	w := gopodCardWatches.roots[root]
	if w == nil {
		fd, err := syscall.InotifyInit1(syscall.IN_NONBLOCK | syscall.IN_CLOEXEC)
		if err != nil {
			return 0, false
		}
		w = &gopodCardWatch{fd: fd, dirs: map[int32]string{}}
		w.addTree(root)
		gopodCardWatches.roots[root] = w
	}
	if w.fd < 0 {
		return 0, false
	}
	buf := make([]byte, 64*1024)
	for {
		n, err := syscall.Read(w.fd, buf)
		if n <= 0 || err != nil {
			break
		}
		w.gen++
		for i := 0; i+syscall.SizeofInotifyEvent <= n; {
			e := (*syscall.InotifyEvent)(unsafe.Pointer(&buf[i]))
			name := ""
			if e.Len > 0 {
				raw := buf[i+syscall.SizeofInotifyEvent : i+syscall.SizeofInotifyEvent+int(e.Len)]
				name = strings.TrimRight(string(raw), "\x00")
			}
			if e.Mask&syscall.IN_Q_OVERFLOW != 0 {
				w.gen++
			}
			if e.Mask&syscall.IN_ISDIR != 0 && e.Mask&(syscall.IN_CREATE|syscall.IN_MOVED_TO) != 0 {
				if base, ok := w.dirs[e.Wd]; ok && name != "" {
					w.addTree(filepath.Join(base, name))
				}
			}
			i += syscall.SizeofInotifyEvent + int(e.Len)
		}
	}
	return w.gen, true
}

func (w *gopodCardWatch) addTree(root string) {
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return nil
		}
		if p != root && strings.HasPrefix(d.Name(), ".") {
			return fs.SkipDir
		}
		if wd, err := syscall.InotifyAddWatch(w.fd, p, gopodCardWatchMask); err == nil {
			w.dirs[int32(wd)] = p
		}
		return nil
	})
}

// The kept card list: gopodReadChaptersFolder's answer, kept while nothing under the card folders
// or the repo changed and the settings it reads with are the same.
var gopodChaptersKept = struct {
	sync.Mutex
	key      string
	chapters []gopodChapterFolder
	always   []gopodTopicFile
	summary  string
}{}

// gopodChaptersKey: what the card list was read with - "" when it can't be kept.
func gopodChaptersKey() string {
	dir, root := gopodChaptersDir(), gopodRepoRoot()
	if dir == "" {
		return ""
	}
	a, ok1 := gopodCardPulse(dir)
	b, ok2 := gopodCardPulse(root)
	if !ok1 || !ok2 {
		return ""
	}
	docs, _ := gopodTopicRootDocsSetting.Load().([]string)
	return dir + "\x00" + root + "\x00" + strconv.FormatUint(a, 10) + "/" + strconv.FormatUint(b, 10) + "\x00" +
		strings.Join(docs, "\n") + "\x00" + strings.Join(gopodHeadCards, "\n") + "\x00" + gopodSameWords
}
