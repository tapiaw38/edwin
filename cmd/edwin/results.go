package main

import (
	"strconv"
	"sync/atomic"

	"github.com/diamondburned/gotk4/pkg/glib/v2"
	"github.com/diamondburned/gotk4/pkg/gtk/v3"
	"github.com/tapiaw38/edwin/internal/config"
	"github.com/tapiaw38/edwin/internal/modules"
)

const (
	resultBatchSize   = 20
	resultsPageSize   = 60
	loadMoreThreshold = 480
	staggeredRows     = 8
)

var rowEntrance bool

func clearResultRows() {
	resetShortcutBadges()
	isClearing = true
	defer func() { isClearing = false }()

	for {
		row := listBox.RowAtIndex(0)
		if row == nil {
			return
		}
		listBox.Remove(row)
	}
}

func setResults(results []modules.Result) {
	clearResultRows()
	currentResults = results
	resultsRenderedN = 0
	resultsLoadingMore = false

	if len(results) == 0 {
		resultsScroll.Hide()
		return
	}

	rowEntrance = config.Expressive() && !resultsScroll.Visible()
	listBox.Show()
	resultsScroll.Show()

	scheduleResultRendering(atomic.AddUint64(&resultsRenderVersion, 1))
}

func renderNextResultChunk() bool {
	if resultsRenderedN >= len(currentResults) {
		return false
	}
	start := resultsRenderedN
	end := min(start+resultBatchSize, len(currentResults))

	for i, r := range currentResults[start:end] {
		row := createResultRow(r, start+i)
		if rowEntrance && start+i < staggeredRows {
			addEntranceClass(row, start+i)
		}
		listBox.Add(row)
		row.ShowAll()
	}
	resultsRenderedN = end

	if start == 0 {
		selectFirstRow()
	}
	return true
}

func addEntranceClass(row *gtk.ListBoxRow, index int) {
	ctx := row.StyleContext()
	ctx.AddClass("edwin-enter")
	if index > 0 {
		ctx.AddClass("edwin-enter-" + strconv.Itoa(index))
	}
}

func selectFirstRow() {
	if first := listBox.RowAtIndex(0); first != nil {
		listBox.SelectRow(first)
	}
}

func scheduleResultRendering(version uint64) {
	if atomic.LoadUint64(&resultsRenderVersion) != version {
		return
	}
	if !renderNextResultChunk() {
		return
	}
	if resultsRenderedN < len(currentResults) && resultsRenderedN < resultsPageSize {
		glib.IdleAdd(func() { scheduleResultRendering(version) })
	}
}

func maybeLoadMoreResults() {
	if resultsScroll == nil || resultsLoadingMore || resultsRenderedN >= len(currentResults) {
		return
	}
	adj := resultsScroll.VAdjustment()
	if adj == nil {
		return
	}
	if adj.Value()+adj.PageSize() < adj.Upper()-loadMoreThreshold {
		return
	}

	resultsLoadingMore = true
	glib.IdleAdd(func() {
		resultsLoadingMore = false
		renderNextResultChunk()
	})
}
