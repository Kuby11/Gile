package disk

import "sync"

type folderToRead struct {
	node Node
	path string
}

// folderQueue hands out folders to the workers of a scan. A worker takes a
// folder with next, and gives back the folders it found in it with finish.
type folderQueue struct {
	mutex   sync.Mutex
	changed *sync.Cond

	waiting []folderToRead
	reading int // folders taken but not finished, which may still add others
}

func newFolderQueue(first folderToRead) *folderQueue {
	queue := &folderQueue{waiting: []folderToRead{first}}
	queue.changed = sync.NewCond(&queue.mutex)

	return queue
}

// next waits for a folder to read. It returns false once all are read.
func (q *folderQueue) next() (folder folderToRead, ok bool) {
	q.mutex.Lock()
	defer q.mutex.Unlock()

	for len(q.waiting) == 0 && q.reading > 0 {
		q.changed.Wait()
	}

	if len(q.waiting) == 0 {
		return folderToRead{}, false
	}

	// The newest first: going deep before going wide keeps the queue short.
	last := len(q.waiting) - 1
	folder = q.waiting[last]
	q.waiting = q.waiting[:last]
	q.reading++

	return folder, true
}

func (q *folderQueue) finish(found []folderToRead) {
	q.mutex.Lock()
	defer q.mutex.Unlock()

	q.waiting = append(q.waiting, found...)
	q.reading--

	q.changed.Broadcast()
}
