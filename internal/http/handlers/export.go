package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// ExportErrataJSON exports errata as JSON
func (h *Handler) ExportErrataJSON(w http.ResponseWriter, r *http.Request) {
	bookID := extractBookIDFromExportPath(r.URL.Path)

	book, err := h.DB.GetBook(bookID)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	editions, err := h.DB.GetEditionsByBook(bookID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	type ExportItem struct {
		Edition     string `json:"edition"`
		PageLabel   string `json:"page_label"`
		Body        string `json:"body"`
		IsFixed     bool   `json:"is_fixed"`
		FixedFrom   string `json:"fixed_from,omitempty"`
		CreatedAt   string `json:"created_at"`
	}

	var exportData []ExportItem

	for _, edition := range editions {
		errata, err := h.DB.GetErrataByEdition(edition.BookID, edition.ID)
		if err != nil {
			continue
		}

		for _, item := range errata {
			exportItem := ExportItem{
				Edition:   edition.Label,
				PageLabel: item.PageNorm,
				Body:      item.Body,
				IsFixed:   item.IsFixed,
				CreatedAt: item.CreatedAt.Format("2006-01-02 15:04:05"),
			}

			if item.FixedFromEdition != nil {
				exportItem.FixedFrom = item.FixedFromEdition.Label
			}

			exportData = append(exportData, exportItem)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s-errata.json", book.ID))

	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	encoder.Encode(exportData)
}

// ExportErrataMarkdown exports errata for a specific edition as Markdown
func (h *Handler) ExportErrataMarkdown(w http.ResponseWriter, r *http.Request) {
	// Parse URL: /export/{book_id}/e/{edition_id}/errata.md
	path := strings.TrimPrefix(r.URL.Path, "/export/")
	parts := strings.Split(path, "/")

	if len(parts) < 4 {
		http.NotFound(w, r)
		return
	}

	bookID := parts[0]
	editionID := parts[2]

	book, err := h.DB.GetBook(bookID)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	edition, err := h.DB.GetEdition(bookID, editionID)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	errata, err := h.DB.GetErrataByEdition(bookID, editionID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s-%s-errata.md", book.ID, edition.ID))

	fmt.Fprintf(w, "# %s - 正誤表\n\n", book.Title)
	fmt.Fprintf(w, "## %s\n\n", edition.Label)

	if len(errata) == 0 {
		fmt.Fprintf(w, "*この版には正誤情報がありません*\n\n")
		return
	}

	for _, item := range errata {
		status := "❌ 未修整"
		if item.IsFixed {
			status = "✅ 修正済み"
			if item.FixedFromEdition != nil {
				status += fmt.Sprintf(" (%sから)", item.FixedFromEdition.Label)
			}
		}

		fmt.Fprintf(w, "### ページ %s %s\n\n", item.PageLabel, status)
		fmt.Fprintf(w, "%s\n\n", item.Body)
		fmt.Fprintf(w, "*登録日時: %s*\n\n", item.CreatedAt.Format("2006-01-02 15:04:05"))
		fmt.Fprintf(w, "---\n\n")
	}
}

func extractBookIDFromExportPath(path string) string {
	// /export/{book_id}/errata.json -> book_id
	parts := strings.Split(strings.TrimPrefix(path, "/export/"), "/")
	if len(parts) > 0 {
		return parts[0]
	}
	return ""
}
