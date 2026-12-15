package main

import (
	"strconv"

	"github.com/volcanicll/diffscope/internal/github"
)

// annotationKey identifies one side and line in a file. The index is rebuilt
// when review data changes, rather than scanning every annotation per row.
type annotationKey struct {
	path string
	side side
	line int
}

type annotationSummary struct {
	count    int
	critical bool
	ai       bool
}

type annotationLookup struct {
	key    string
	byLine map[annotationKey]annotationSummary
	byFile map[string][]*github.Thread
}

func (w *window) rebuildAnnotationIndex() {
	idx := annotationLookup{key: w.annotationVersion(), byLine: map[annotationKey]annotationSummary{}, byFile: map[string][]*github.Thread{}}
	for _, cm := range w.comments {
		k := annotationKey{cm.path, cm.side, cm.line}
		s := idx.byLine[k]
		s.count++
		idx.byLine[k] = s
	}
	for path, notes := range w.notes {
		for _, nt := range notes {
			if nt.file {
				continue
			}
			k := annotationKey{path, nt.side, nt.line}
			s := idx.byLine[k]
			s.count++
			s.ai = true
			s.critical = s.critical || nt.critical
			idx.byLine[k] = s
		}
	}
	if w.pr != nil && w.pr.reviews != nil {
		for _, th := range w.pr.reviews.Threads {
			if th.Outdated || th.Line == 0 {
				continue
			}
			sd := sideNew
			if th.Side == github.Left {
				sd = sideOld
			}
			k := annotationKey{th.Path, sd, th.Line}
			s := idx.byLine[k]
			s.count++
			idx.byLine[k] = s
			idx.byFile[th.Path] = append(idx.byFile[th.Path], th)
		}
	}
	w.annotationIndex = idx
}

func (w *window) annotationVersion() string {
	return strconv.Itoa(len(w.comments)) + ":" + strconv.Itoa(len(w.notes)) + ":" + strconv.Itoa(len(w.threadsAll()))
}

func (w *window) threadsAll() []*github.Thread {
	if w.pr == nil || w.pr.reviews == nil {
		return nil
	}
	return w.pr.reviews.Threads
}

func (w *window) annotationSummary(path string, sd side, line int) annotationSummary {
	if w.annotationIndex.key != w.annotationVersion() {
		w.rebuildAnnotationIndex()
	}
	return w.annotationIndex.byLine[annotationKey{path, sd, line}]
}
