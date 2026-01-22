package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"seigo/internal/http/middleware"
	"seigo/internal/model"
	"seigo/internal/page"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"
)

// GitHubからエクスポートされたデータの構造
type ImportData struct {
	Repository string        `json:"repository"`
	ExportedAt time.Time     `json:"exported_at"`
	Issues     []ImportIssue `json:"issues"`
}

type ImportIssue struct {
	IssueNumber int             `json:"issue_number"`
	Title       string          `json:"title"`
	PageLabel   string          `json:"page_label"`
	Body        string          `json:"body"`
	CreatedAt   time.Time       `json:"created_at"`
	Author      string          `json:"author"`
	Comments    []ImportComment `json:"comments"`
}

type ImportComment struct {
	Body      string    `json:"body"`
	Author    string    `json:"author"`
	CreatedAt time.Time `json:"created_at"`
}

// ImportPage shows the import page
func (h *Handler) ImportPage(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		http.Redirect(w, r, "/auth/login", http.StatusSeeOther)
		return
	}

	// システム管理者のみアクセス可能
	if !h.IsSystemAdminOrInDB(user.GitHubID) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	// 書籍一覧を取得
	books, err := h.DB.GetAllBooks()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"User":    user,
		"Books":   books,
		"Request": r,
	}

	if err := h.Templates.ExecuteTemplate(w, "import.html", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// ImportFromGitHub imports data from GitHub export JSON
func (h *Handler) ImportFromGitHub(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		http.Redirect(w, r, "/auth/login", http.StatusSeeOther)
		return
	}

	// システム管理者のみアクセス可能
	if !h.IsSystemAdminOrInDB(user.GitHubID) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	bookID := r.FormValue("book_id")
	editionID := r.FormValue("edition_id")
	jsonData := r.FormValue("json_data")

	if bookID == "" || editionID == "" || jsonData == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	// JSONをパース
	var importData ImportData
	if err := json.Unmarshal([]byte(jsonData), &importData); err != nil {
		http.Error(w, fmt.Sprintf("Invalid JSON: %v", err), http.StatusBadRequest)
		return
	}

	// インポート処理
	stats, err := h.importIssues(editionID, user.GitHubID, importData)
	if err != nil {
		http.Error(w, fmt.Sprintf("Import failed: %v", err), http.StatusInternalServerError)
		return
	}

	// 結果を表示
	message := fmt.Sprintf("Import completed successfully!\n"+
		"Pages: %d\n"+
		"Errata: %d\n"+
		"Posts: %d\n"+
		"Users: %d",
		stats.PagesCreated, stats.ErrataCreated, stats.PostsCreated, stats.UsersCreated)

	http.Redirect(w, r, fmt.Sprintf("/admin/import?success=%s", message), http.StatusSeeOther)
}

type ImportStats struct {
	PagesCreated  int
	ErrataCreated int
	PostsCreated  int
	UsersCreated  int
}

func (h *Handler) importIssues(editionID, importerGitHubID string, data ImportData) (*ImportStats, error) {
	stats := &ImportStats{}

	// Get book_id from edition
	var bookID string
	err := h.DB.QueryRow("SELECT book_id FROM editions WHERE id = ?", editionID).Scan(&bookID)
	if err != nil {
		return stats, fmt.Errorf("failed to get book_id for edition %s: %w", editionID, err)
	}

	// ユーザーのマッピング（GitHubユーザー名 -> システムユーザー）
	userMap := make(map[string]*model.User)

	for _, issue := range data.Issues {
		if issue.PageLabel == "" {
			continue // ページ番号が抽出できなかったissueはスキップ
		}

		// ページを作成または取得
		pageNorm := page.NormalizePageLabel(issue.PageLabel)
		_, err := h.DB.GetPage(bookID, editionID, pageNorm)
		if err != nil {
			// ページが存在しない場合は作成
			_, err := h.DB.UpsertPage(editionID, issue.PageLabel, nil)
			if err != nil {
				return stats, fmt.Errorf("failed to create page %s: %v", issue.PageLabel, err)
			}
			stats.PagesCreated++
		}

		// 作成者のユーザーを取得または作成
		creatorGitHubID := h.getOrCreateUser(issue.Author, userMap, stats)

		// 正誤（item）を作成
		if strings.TrimSpace(issue.Body) != "" {
			itemID := ulid.Make().String()
			now := time.Now().UTC().Format(time.RFC3339)

			_, err := h.DB.Exec(`
				INSERT INTO items (id, edition_id, page_norm, item_type, body, is_fixed, created_by, updated_by, created_at, updated_at)
				VALUES (?, ?, ?, 'erratum', ?, 0, ?, ?, ?, ?)
			`, itemID, editionID, pageNorm, issue.Body, creatorGitHubID, creatorGitHubID, issue.CreatedAt.Format(time.RFC3339), now)

			if err != nil {
				return stats, fmt.Errorf("failed to create erratum for page %s: %v", issue.PageLabel, err)
			}
			stats.ErrataCreated++
		}

		// コメントを投稿（posts）として作成
		for _, comment := range issue.Comments {
			if strings.TrimSpace(comment.Body) == "" {
				continue
			}

			commentAuthorGitHubID := h.getOrCreateUser(comment.Author, userMap, stats)

			postID := ulid.Make().String()

			_, err := h.DB.Exec(`
				INSERT INTO posts (id, edition_id, page_norm, body, created_by, created_at)
				VALUES (?, ?, ?, ?, ?, ?)
			`, postID, editionID, pageNorm, comment.Body, commentAuthorGitHubID, comment.CreatedAt.Format(time.RFC3339))

			if err != nil {
				return stats, fmt.Errorf("failed to create post for page %s: %v", issue.PageLabel, err)
			}
			stats.PostsCreated++
		}
	}

	return stats, nil
}

func (h *Handler) getOrCreateUser(githubUsername string, userMap map[string]*model.User, stats *ImportStats) string {
	// キャッシュにあればそれを返す
	if user, ok := userMap[githubUsername]; ok {
		return user.GitHubID
	}

	// GitHubユーザー名から仮のGitHub IDを生成（実際のIDは取得できないため）
	// システム内では "gh_" + ユーザー名 をIDとして使用
	githubID := "gh_" + githubUsername

	// ユーザーが既に存在するか確認
	user, err := h.DB.GetUser(githubID)
	if err != nil {
		// 存在しない場合は作成
		if err := h.DB.UpsertUser(githubID, githubUsername, nil, nil); err == nil {
			user, _ = h.DB.GetUser(githubID)
			stats.UsersCreated++
		}
	}

	if user != nil {
		userMap[githubUsername] = user
		return user.GitHubID
	}

	// エラーの場合はダミーIDを返す
	return "unknown"
}

// GetEditionsAPI returns editions for a book as JSON
func (h *Handler) GetEditionsAPI(w http.ResponseWriter, r *http.Request) {
	// URLから book_id を抽出
	path := strings.TrimPrefix(r.URL.Path, "/api/books/")
	parts := strings.Split(path, "/")
	if len(parts) < 2 {
		http.Error(w, "Invalid path", http.StatusBadRequest)
		return
	}
	bookID := parts[0]

	editions, err := h.DB.GetEditionsByBook(bookID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// JSON形式で返す
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(editions)
}
