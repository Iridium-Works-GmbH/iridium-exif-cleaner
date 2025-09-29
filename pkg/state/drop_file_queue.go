package state

import (
	"iridium-exif-cleaner/pkg/exif"
	"iridium-exif-cleaner/pkg/iptc"
	"iridium-exif-cleaner/pkg/storage"
	"iridium-exif-cleaner/pkg/ui"
	"iridium-exif-cleaner/pkg/xmp"
	"maps"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
)

type DropFile struct {
	uri              fyne.URI
	path             string
	name             string
	before_exif_keys int
	before_xmp_keys  int
	before_iptc_keys int

	hasExif bool
	hasXMP  bool
	hasIPTC bool
}

type DropFiles struct {
	mu    sync.RWMutex
	files map[string]*DropFile

	widget *fyne.Container
	queue  chan *DropFile
}

func NewDropFiles() *DropFiles {
	q := &DropFiles{
		files: make(map[string]*DropFile),
		queue: make(chan *DropFile, 1000),
	}
	q.Refresh()

	return q
}

func (q *DropFiles) Widget() *fyne.Container {
	return q.widget
}
func (q *DropFiles) Length() int {
	q.mu.RLock()
	defer q.mu.RUnlock()
	return len(q.files)
}
func (q *DropFiles) items() map[string]*DropFile {
	q.mu.RLock()
	defer q.mu.RUnlock()
	return maps.Clone(q.files)
}

func (q *DropFiles) AppendItems(uris []fyne.URI) {
	storage.LogInfo("queued items to clean: %#v", uris)

	items := q.items()
	fresh := make([]fyne.URI, 0)
	for _, incoming := range uris {
		key := incoming.Path()
		_, already := items[key]
		if already {
			continue
		}

		fresh = append(fresh, incoming)
	}

	if len(fresh) == 0 {
		return
	}

	added := []*DropFile{}
	q.mu.Lock()
	for _, uri := range uris {
		hasExif, exifSize, err := exif.HasExif(uri.Path())
		if err != nil {
			q.mu.Unlock()
			panic(err)
		}

		hasXMP, err := xmp.HasXMP(uri.Path())
		if err != nil {
			q.mu.Unlock()
			panic(err)
		}

		hasIPTC, err := iptc.HasIPTC(uri.Path())
		if err != nil {
			q.mu.Unlock()
			panic(err)
		}

		// For now, set counts to 1 if metadata exists, 0 otherwise
		xmpCount := 0
		if hasXMP {
			xmpCount = 1
		}
		iptcCount := 0
		if hasIPTC {
			iptcCount = 1
		}

		item := &DropFile{
			uri:              uri,
			path:             uri.Path(),
			name:             uri.Name(),
			hasExif:          hasExif,
			hasXMP:           hasXMP,
			hasIPTC:          hasIPTC,
			before_exif_keys: exifSize,
			before_xmp_keys:  xmpCount,
			before_iptc_keys: iptcCount,
		}

		q.files[item.path] = item
		added = append(added, item)

		card := ui.FileCard(uri, item.hasExif, item.hasXMP, item.hasIPTC, 
			item.before_exif_keys, item.before_xmp_keys, item.before_iptc_keys)
		q.widget.Add(card)
	}
	q.mu.Unlock()

	q.widget.Refresh()

	// send to processing
	for _, entry := range added {
		q.queue <- entry
	}
}

func (q *DropFiles) Refresh() {
	q.mu.RLock()
	if q.widget == nil {
		q.widget = container.NewVBox()
	} else {
		q.widget.RemoveAll()
	}

	for _, item := range q.files {
		q.files[item.path] = item
		storage.LogDebug("%s, %#v", item.path, item.hasExif)
		card := ui.FileCard(item.uri, item.hasExif, item.hasXMP, item.hasIPTC,
			item.before_exif_keys, item.before_xmp_keys, item.before_iptc_keys)
		q.widget.Add(card)
	}
	q.mu.RUnlock()

	q.widget.Refresh()

	// no sending to channel since this is just a rebuild
}
