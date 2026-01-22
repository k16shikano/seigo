package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"seigo/internal/model"
	"sort"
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
		Edition    string  `json:"edition"`
		PageLabel  string  `json:"page_label"`
		ItemType   string  `json:"item_type"` // "erratum" or "reference"
		Location   *string `json:"location,omitempty"`
		Correction *string `json:"correction,omitempty"`
		Note       *string `json:"note,omitempty"`
		Body       string  `json:"body,omitempty"` // For reference items
		IsFixed    bool    `json:"is_fixed,omitempty"`
		FixedFrom  string  `json:"fixed_from,omitempty"`
		CreatedAt  string  `json:"created_at"`
	}

	var exportData []ExportItem

	for _, edition := range editions {
		// Get errata
		errata, err := h.DB.GetErrataByEdition(edition.BookID, edition.ID)
		if err != nil {
			continue
		}

		for _, item := range errata {
			exportItem := ExportItem{
				Edition:    edition.Label,
				PageLabel:  item.PageLabel,
				ItemType:   "erratum",
				Location:   item.Location,
				Correction: item.Correction,
				Note:       item.Note,
				IsFixed:    item.IsFixed,
				CreatedAt:  item.CreatedAt.Format("2006-01-02 15:04:05"),
			}

			if item.FixedFromEdition != nil {
				exportItem.FixedFrom = item.FixedFromEdition.Label
			}

			exportData = append(exportData, exportItem)
		}

		// Get references
		references, err := h.DB.GetReferencesByEdition(edition.BookID, edition.ID)
		if err != nil {
			continue
		}

		for _, item := range references {
			exportItem := ExportItem{
				Edition:   edition.Label,
				PageLabel: item.PageLabel,
				ItemType:  "reference",
				Body:      item.Body,
				CreatedAt: item.CreatedAt.Format("2006-01-02 15:04:05"),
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

	// Get references as well
	references, err := h.DB.GetReferencesByEdition(bookID, editionID)
	if err != nil {
		// Continue even if references fail
		references = []model.PageItem{}
	}

	// Group items by page
	type PageGroup struct {
		PageNorm   string
		PageLabel  string
		PageSort   int
		Errata     []model.PageItem
		References []model.PageItem
	}

	pageMap := make(map[string]*PageGroup)

	for _, item := range errata {
		if _, exists := pageMap[item.PageNorm]; !exists {
			// Get page_sort from pages table
			pageSort := 999999 // Default for missing pages
			page, err := h.DB.GetPage(bookID, editionID, item.PageNorm)
			if err == nil && page.PageSort != nil {
				pageSort = *page.PageSort
			}
			pageMap[item.PageNorm] = &PageGroup{
				PageNorm:   item.PageNorm,
				PageLabel:  item.PageLabel,
				PageSort:   pageSort,
				Errata:     []model.PageItem{},
				References: []model.PageItem{},
			}
		}
		pageMap[item.PageNorm].Errata = append(pageMap[item.PageNorm].Errata, item)
	}

	for _, item := range references {
		if _, exists := pageMap[item.PageNorm]; !exists {
			// Get page_sort from pages table
			pageSort := 999999 // Default for missing pages
			page, err := h.DB.GetPage(bookID, editionID, item.PageNorm)
			if err == nil && page.PageSort != nil {
				pageSort = *page.PageSort
			}
			pageMap[item.PageNorm] = &PageGroup{
				PageNorm:   item.PageNorm,
				PageLabel:  item.PageLabel,
				PageSort:   pageSort,
				Errata:     []model.PageItem{},
				References: []model.PageItem{},
			}
		}
		pageMap[item.PageNorm].References = append(pageMap[item.PageNorm].References, item)
	}

	// Sort pages by page_sort
	var pages []*PageGroup
	for _, pg := range pageMap {
		pages = append(pages, pg)
	}
	sort.Slice(pages, func(i, j int) bool {
		return pages[i].PageSort < pages[j].PageSort
	})

	for _, pageGroup := range pages {

		fmt.Fprintf(w, "### ページ %s\n\n", pageGroup.PageLabel)

		// Output errata
		if len(pageGroup.Errata) > 0 {
			fmt.Fprintf(w, "#### 正誤\n\n")
			for _, item := range pageGroup.Errata {
				status := "未修整"
				if item.IsFixed {
					status = "修正済み"
					if item.FixedFromEdition != nil {
						status += fmt.Sprintf("（%sから）", item.FixedFromEdition.Label)
					}
				}

				// Output location
				if item.Location != nil && *item.Location != "" {
					fmt.Fprintf(w, "**場所:** %s\n\n", *item.Location)
				}

				// Output correction
				if item.Correction != nil && *item.Correction != "" {
					fmt.Fprintf(w, "**訂正:**\n\n%s\n\n", *item.Correction)
				}

				// Output note
				if item.Note != nil && *item.Note != "" {
					fmt.Fprintf(w, "**備考:**\n\n%s\n\n", *item.Note)
				}

				fmt.Fprintf(w, "**状態:** %s  \n", status)
				fmt.Fprintf(w, "*登録日時: %s*\n\n", item.CreatedAt.Format("2006-01-02 15:04:05"))
			}
		}

		// Output references
		if len(pageGroup.References) > 0 {
			fmt.Fprintf(w, "#### 参考情報\n\n")
			for _, item := range pageGroup.References {
				fmt.Fprintf(w, "%s\n\n", item.Body)
				fmt.Fprintf(w, "*登録日時: %s*\n\n", item.CreatedAt.Format("2006-01-02 15:04:05"))
			}
		}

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
