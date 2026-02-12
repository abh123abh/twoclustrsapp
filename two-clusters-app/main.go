// // package main

// // import (
// // 	"context"
// // 	"encoding/json"
// // 	"fmt"
// // 	"io"
// // 	"log"
// // 	"net/http"
// // 	"os"
// // 	"time"
// // )

// // type FanoutResult struct {
// // 	Status int    `json:"status,omitempty"`
// // 	Body   string `json:"body,omitempty"`
// // 	Error  string `json:"error,omitempty"`
// // }

// // type FanoutResponse struct {
// // 	ClusterA FanoutResult `json:"cluster_a"`
// // 	ClusterB FanoutResult `json:"cluster_b"`
// // }

// // func callURL(ctx context.Context, client *http.Client, url string) FanoutResult {
// // 	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
// // 	if err != nil {
// // 		return FanoutResult{Error: err.Error()}
// // 	}

// // 	resp, err := client.Do(req)
// // 	if err != nil {
// // 		return FanoutResult{Error: err.Error()}
// // 	}
// // 	defer resp.Body.Close()

// // 	b, err := io.ReadAll(resp.Body)
// // 	if err != nil {
// // 		return FanoutResult{Status: resp.StatusCode, Error: err.Error()}
// // 	}

// // 	return FanoutResult{Status: resp.StatusCode, Body: string(b)}
// // }

// // func fanoutHandler(w http.ResponseWriter, r *http.Request, client *http.Client) {
// // 	urlA := "http://host.minikube.internal:8080/a/"
// // 	urlB := "http://host.minikube.internal:8080/b/"

// // 	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
// // 	defer cancel()

// // 	chA := make(chan FanoutResult, 1)
// // 	chB := make(chan FanoutResult, 1)

// // 	go func() { chA <- callURL(ctx, client, urlA) }()
// // 	go func() { chB <- callURL(ctx, client, urlB) }()

// // 	out := FanoutResponse{
// // 		ClusterA: <-chA,
// // 		ClusterB: <-chB,
// // 	}

// // 	w.Header().Set("Content-Type", "application/json")
// // 	_ = json.NewEncoder(w).Encode(out)
// // }

// // func callBHandler(w http.ResponseWriter, r *http.Request, client *http.Client) {
// // 	urlB := "http://host.minikube.internal:8080/b/"

// // 	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
// // 	defer cancel()

// // 	res := callURL(ctx, client, urlB)

// // 	// Return same status code as B if available; otherwise 502
// // 	if res.Error != "" {
// // 		http.Error(w, "failed to call cluster-b: "+res.Error, http.StatusBadGateway)
// // 		return
// // 	}

// // 	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
// // 	w.WriteHeader(res.Status)
// // 	_, _ = io.WriteString(w, res.Body)
// // }

// // func main() {
// // 	clusterName := os.Getenv("CLUSTER_NAME")
// // 	if clusterName == "" {
// // 		clusterName = "unknown"
// // 	}

// // 	client := &http.Client{Timeout: 2 * time.Second}

// // 	// http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
// // 	// 	switch r.URL.Path {
// // 	// 	case "/fanout":
// // 	// 		fanoutHandler(w, r, client)
// // 	// 		return
// // 	// 	case "/call-b":
// // 	// 		callBHandler(w, r, client)
// // 	// 		return
// // 	// 	default:
// // 	// 		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
// // 	// 		fmt.Fprintf(w, "Hello from VS Code! Cluster = %s\n", clusterName)
// // 	// 	}
// // 	// })
// // 	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
// // 		//  ADD THIS LINE (or block) HERE
// // 		log.Printf("REQ cluster=%s method=%s path=%s at=%s\n",
// // 			clusterName,
// // 			r.Method,
// // 			r.URL.Path,
// // 			time.Now().Format(time.RFC3339),
// // 		)

// // 		switch r.URL.Path {
// // 		case "/fanout":
// // 			fanoutHandler(w, r, client)
// // 			return
// // 		case "/call-b":
// // 			callBHandler(w, r, client)
// // 			return
// // 		default:
// // 			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
// // 			fmt.Fprintf(w, "Hello from VS Code! Cluster = %s\n", clusterName)
// // 		}
// // 	})

// // 	log.Fatal(http.ListenAndServe(":8080", nil))
// // }

// package main

// import (
// 	"database/sql"
// 	"encoding/json"
// 	"errors"
// 	"log"
// 	"net/http"
// 	"os"
// 	"strconv"
// 	"strings"
// 	"time"

// 	_ "github.com/go-sql-driver/mysql"
// )

// type App struct {
// 	DB          *sql.DB
// 	ClusterName string
// 	Mode        string // "writer" or "shadow"
// }

// type Todo struct {
// 	ID        int64     `json:"id"`
// 	Title     string    `json:"title"`
// 	Done      bool      `json:"done"`
// 	CreatedAt time.Time `json:"created_at"`
// }

// type CreateTodoRequest struct {
// 	Title string `json:"title"`
// }

// type UpdateTodoRequest struct {
// 	Title *string `json:"title,omitempty"`
// 	Done  *bool   `json:"done,omitempty"`
// }

// func main() {
// 	clusterName := getenv("CLUSTER_NAME", "unknown")
// 	mode := strings.ToLower(getenv("APP_MODE", "writer")) // writer|shadow
// 	dsn := os.Getenv("MYSQL_DSN")

// 	if dsn == "" {
// 		log.Fatal("MYSQL_DSN is not set (expected like: appuser:apppass@tcp(mysql:3306)/hello?parseTime=true)")
// 	}

// 	db := connectDB(dsn)
// 	defer db.Close()

// 	if err := ensureTables(db); err != nil {
// 		log.Fatal("failed to ensure tables:", err)
// 	}

// 	app := &App{
// 		DB:          db,
// 		ClusterName: clusterName,
// 		Mode:        mode,
// 	}

// 	mux := http.NewServeMux()

// 	mux.HandleFunc("/", app.handleRoot)
// 	mux.HandleFunc("/healthz", app.handleHealth)

// 	// Todos
// 	mux.HandleFunc("/todos", app.handleTodos)     // GET list, POST create
// 	mux.HandleFunc("/todos/", app.handleTodoByID) // PATCH update, DELETE delete

// 	addr := ":8080"
// 	log.Printf("starting server on %s (cluster=%s mode=%s)", addr, clusterName, mode)
// 	log.Fatal(http.ListenAndServe(addr, logMiddleware(mux)))
// }

// func connectDB(dsn string) *sql.DB {
// 	db, err := sql.Open("mysql", dsn)
// 	if err != nil {
// 		log.Fatal("failed to open db:", err)
// 	}

// 	// reasonable pool settings for a small service
// 	db.SetMaxOpenConns(10)
// 	db.SetMaxIdleConns(5)
// 	db.SetConnMaxLifetime(5 * time.Minute)

// 	if err := db.Ping(); err != nil {
// 		log.Fatal("failed to ping db:", err)
// 	}

// 	log.Println("✅ connected to MySQL")
// 	return db
// }

// func ensureTables(db *sql.DB) error {
// 	_, err := db.Exec(`
// CREATE TABLE IF NOT EXISTS todos (
//   id BIGINT AUTO_INCREMENT PRIMARY KEY,
//   title VARCHAR(255) NOT NULL,
//   done BOOLEAN NOT NULL DEFAULT FALSE,
//   created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
// );`)
// 	if err != nil {
// 		return err
// 	}
// 	log.Println("✅ ensured table hello.todos exists (via DSN database)")
// 	return nil
// }

// func (a *App) handleRoot(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
// 	w.WriteHeader(http.StatusOK)
// 	_, _ = w.Write([]byte("Hello12 from two-clusters-app! Cluster = " + a.ClusterName + "\n"))
// }

// func (a *App) handleHealth(w http.ResponseWriter, r *http.Request) {
// 	if err := a.DB.Ping(); err != nil {
// 		http.Error(w, "db unhealthy", http.StatusServiceUnavailable)
// 		return
// 	}
// 	w.WriteHeader(http.StatusOK)
// }

// func (a *App) handleTodos(w http.ResponseWriter, r *http.Request) {
// 	switch r.Method {
// 	case http.MethodPost:
// 		// ✅ Mirrored traffic should not duplicate writes:
// 		// shadow cluster receives POST but does NOT persist.
// 		if a.Mode == "shadow" {
// 			w.WriteHeader(http.StatusNoContent) // 204
// 			return
// 		}

// 		var req CreateTodoRequest
// 		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
// 			http.Error(w, "invalid json", http.StatusBadRequest)
// 			return
// 		}
// 		req.Title = strings.TrimSpace(req.Title)
// 		if req.Title == "" {
// 			http.Error(w, "title required", http.StatusBadRequest)
// 			return
// 		}

// 		res, err := a.DB.Exec(`INSERT INTO todos(title, done) VALUES (?, ?)`, req.Title, false)
// 		if err != nil {
// 			http.Error(w, "db insert failed", http.StatusInternalServerError)
// 			return
// 		}
// 		id, _ := res.LastInsertId()

// 		t, err := getTodo(a.DB, id)
// 		if err != nil {
// 			log.Printf("db read failed (id=%d): %v", id, err)
// 			http.Error(w, "db read failed", http.StatusInternalServerError)
// 			return
// 		}

// 		writeJSON(w, http.StatusCreated, t)

// 	case http.MethodGet:
// 		todos, err := listTodos(a.DB)
// 		if err != nil {
// 			http.Error(w, "db query failed", http.StatusInternalServerError)
// 			return
// 		}
// 		writeJSON(w, http.StatusOK, todos)

// 	default:
// 		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
// 	}
// }

// func (a *App) handleTodoByID(w http.ResponseWriter, r *http.Request) {
// 	id, err := parseID(r.URL.Path, "/todos/")
// 	if err != nil {
// 		http.Error(w, "invalid id", http.StatusBadRequest)
// 		return
// 	}

// 	switch r.Method {
// 	case http.MethodPatch:
// 		if a.Mode == "shadow" {
// 			w.WriteHeader(http.StatusNoContent)
// 			return
// 		}

// 		var req UpdateTodoRequest
// 		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
// 			http.Error(w, "invalid json", http.StatusBadRequest)
// 			return
// 		}
// 		if req.Title == nil && req.Done == nil {
// 			http.Error(w, "nothing to update", http.StatusBadRequest)
// 			return
// 		}

// 		q := "UPDATE todos SET "
// 		args := []any{}
// 		sep := ""

// 		if req.Title != nil {
// 			title := strings.TrimSpace(*req.Title)
// 			if title == "" {
// 				http.Error(w, "title cannot be empty", http.StatusBadRequest)
// 				return
// 			}
// 			q += sep + "title = ?"
// 			args = append(args, title)
// 			sep = ", "
// 		}

// 		if req.Done != nil {
// 			q += sep + "done = ?"
// 			args = append(args, *req.Done)
// 			sep = ", "
// 		}

// 		q += " WHERE id = ?"
// 		args = append(args, id)

// 		res, err := a.DB.Exec(q, args...)
// 		if err != nil {
// 			http.Error(w, "db update failed", http.StatusInternalServerError)
// 			return
// 		}
// 		aff, _ := res.RowsAffected()
// 		if aff == 0 {
// 			http.Error(w, "not found", http.StatusNotFound)
// 			return
// 		}

// 		t, err := getTodo(a.DB, id)
// 		if err != nil {
// 			http.Error(w, "db read failed", http.StatusInternalServerError)
// 			return
// 		}
// 		writeJSON(w, http.StatusOK, t)

// 	case http.MethodDelete:
// 		if a.Mode == "shadow" {
// 			w.WriteHeader(http.StatusNoContent)
// 			return
// 		}

// 		res, err := a.DB.Exec(`DELETE FROM todos WHERE id = ?`, id)
// 		if err != nil {
// 			http.Error(w, "db delete failed", http.StatusInternalServerError)
// 			return
// 		}
// 		aff, _ := res.RowsAffected()
// 		if aff == 0 {
// 			http.Error(w, "not found", http.StatusNotFound)
// 			return
// 		}
// 		w.WriteHeader(http.StatusNoContent)

// 	default:
// 		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
// 	}
// }

// func listTodos(db *sql.DB) ([]Todo, error) {
// 	rows, err := db.Query(`SELECT id, title, done, created_at FROM todos ORDER BY id DESC`)
// 	if err != nil {
// 		return nil, err
// 	}
// 	defer rows.Close()

// 	out := []Todo{}
// 	for rows.Next() {
// 		var t Todo
// 		var doneInt int
// 		var created time.Time

// 		if err := rows.Scan(&t.ID, &t.Title, &doneInt, &created); err != nil {
// 			return nil, err
// 		}
// 		t.Done = doneInt != 0
// 		t.CreatedAt = created
// 		out = append(out, t)
// 	}
// 	return out, nil
// }

// func getTodo(db *sql.DB, id int64) (Todo, error) {
// 	var t Todo
// 	var doneInt int
// 	var created time.Time

// 	err := db.QueryRow(`SELECT id, title, done, created_at FROM todos WHERE id = ?`, id).
// 		Scan(&t.ID, &t.Title, &doneInt, &created)
// 	if err != nil {
// 		return Todo{}, err
// 	}

// 	t.Done = doneInt != 0
// 	t.CreatedAt = created
// 	return t, nil
// }

// func parseID(path, prefix string) (int64, error) {
// 	if !strings.HasPrefix(path, prefix) {
// 		return 0, errors.New("bad prefix")
// 	}
// 	rest := strings.TrimPrefix(path, prefix)
// 	if rest == "" || strings.Contains(rest, "/") {
// 		return 0, errors.New("bad id")
// 	}
// 	id, err := strconv.ParseInt(rest, 10, 64)
// 	if err != nil || id <= 0 {
// 		return 0, errors.New("bad id")
// 	}
// 	return id, nil
// }

// func writeJSON(w http.ResponseWriter, status int, v any) {
// 	w.Header().Set("Content-Type", "application/json")
// 	w.WriteHeader(status)
// 	_ = json.NewEncoder(w).Encode(v)
// }

// func getenv(k, def string) string {
// 	v := os.Getenv(k)
// 	if v == "" {
// 		return def
// 	}
// 	return v
// }

//	func logMiddleware(next http.Handler) http.Handler {
//		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
//			start := time.Now()
//			next.ServeHTTP(w, r)
//			log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
//		})
//	}
package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"html/template"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

type App struct {
	DB          *sql.DB
	ClusterName string
	Mode        string // "writer" or "shadow"
}

type Todo struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateTodoRequest struct {
	Title string `json:"title"`
}

type UpdateTodoRequest struct {
	Title *string `json:"title,omitempty"`
	Done  *bool   `json:"done,omitempty"`
}

var rootTmpl = template.Must(template.New("root").Parse(`
<!doctype html>
<html>
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>two-clusters-app</title>
  <style>
    body { font-family: system-ui, Arial; max-width: 860px; margin: 40px auto; padding: 0 16px; }
    .card { background: #f6f6f6; border-radius: 14px; padding: 14px 16px; margin: 14px 0; }
    label { display:block; font-weight: 700; margin: 8px 0 6px; }
    input { width: 100%; padding: 10px 12px; font-size: 16px; border-radius: 10px; border: 1px solid #ddd; }
    button { margin-top: 12px; padding: 10px 14px; font-size: 16px; border-radius: 10px; border: 1px solid #ddd; cursor: pointer; }
    button:disabled { opacity: 0.6; cursor: not-allowed; }
    .row { display:flex; gap: 10px; align-items: center; }
    .grow { flex: 1; }
    ul { margin: 10px 0 0; padding-left: 18px; }
    .muted { color: #555; }
    .err { color: #b00020; }
    code { background: #eee; padding: 2px 6px; border-radius: 6px; }
  </style>
</head>
<body>
  <h1>two-clusters-app</h1>

  <div class="card">
    <div><b>Cluster:</b> {{.ClusterName}}</div>
    <div><b>Mode:</b> {{.Mode}}</div>
    <div class="muted" style="margin-top:6px;">
      This form submits to <code>POST /todos</code> and refreshes the list from <code>GET /todos</code>.
      (Shadow mode will return 204 and not store.)
    </div>
  </div>

  <div class="card">
    <form id="todoForm">
      <label for="title">Title</label>
      <div class="row">
        <input class="grow" id="title" name="title" placeholder="Enter a title..." required />
        <button id="submitBtn" type="submit">Submit</button>
      </div>
      <div id="status" class="muted" style="margin-top:8px;"></div>
      <div id="error" class="err" style="margin-top:8px;"></div>
    </form>
  </div>

  <div class="card">
    <div style="display:flex; justify-content:space-between; align-items:center;">
      <h2 style="margin:0;">Todos</h2>
      <button id="refreshBtn" type="button">Refresh</button>
    </div>
    <ul id="todoList"><li class="muted">Loading…</li></ul>
  </div>

<script>
async function refreshTodos() {
  const list = document.getElementById("todoList");
  const status = document.getElementById("status");
  const err = document.getElementById("error");
  err.textContent = "";
  status.textContent = "Fetching todos…";

  try {
    const res = await fetch("/todos", { method: "GET" });
    if (!res.ok) throw new Error("GET /todos failed: " + res.status);
    const todos = await res.json();

    list.innerHTML = "";
    if (!Array.isArray(todos) || todos.length === 0) {
      list.innerHTML = '<li class="muted">No todos yet.</li>';
    } else {
      for (const t of todos) {
        const li = document.createElement("li");
        li.textContent = "#" + t.id + " — " + t.title + (t.done ? " ✅" : "");
        list.appendChild(li);
      }
    }
    status.textContent = "Loaded " + (todos?.length ?? 0) + " todo(s).";
  } catch (e) {
    status.textContent = "";
    err.textContent = String(e);
    list.innerHTML = '<li class="muted">Could not load todos.</li>';
  }
}

document.getElementById("refreshBtn").addEventListener("click", refreshTodos);

document.getElementById("todoForm").addEventListener("submit", async (ev) => {
  ev.preventDefault();
  const titleEl = document.getElementById("title");
  const submitBtn = document.getElementById("submitBtn");
  const status = document.getElementById("status");
  const err = document.getElementById("error");

  err.textContent = "";
  const title = (titleEl.value || "").trim();
  if (!title) {
    err.textContent = "Title required.";
    return;
  }

  submitBtn.disabled = true;
  status.textContent = "Submitting…";

  try {
    const res = await fetch("/todos", {
      method: "POST",
      headers: {"Content-Type":"application/json"},
      body: JSON.stringify({ title })
    });

    // writer mode returns 201 + JSON
    // shadow mode returns 204
    if (res.status === 204) {
      status.textContent = "Shadow mode: request accepted but NOT stored (204).";
    } else if (res.ok) {
      status.textContent = "Created todo.";
    } else {
      const text = await res.text();
      throw new Error("POST /todos failed: " + res.status + " " + text);
    }

    titleEl.value = "";
    await refreshTodos();
  } catch (e) {
    status.textContent = "";
    err.textContent = String(e);
  } finally {
    submitBtn.disabled = false;
  }
});

refreshTodos();
</script>

</body>
</html>
`))

func main() {
	clusterName := getenv("CLUSTER_NAME", "unknown")
	mode := strings.ToLower(getenv("APP_MODE", "writer")) // writer|shadow
	dsn := os.Getenv("MYSQL_DSN")

	if dsn == "" {
		log.Fatal("MYSQL_DSN is not set (expected like: appuser:apppass@tcp(mysql:3306)/hello?parseTime=true)")
	}

	db := connectDB(dsn)
	defer db.Close()

	if err := ensureTables(db); err != nil {
		log.Fatal("failed to ensure tables:", err)
	}

	app := &App{
		DB:          db,
		ClusterName: clusterName,
		Mode:        mode,
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/", app.handleRoot)
	mux.HandleFunc("/healthz", app.handleHealth)

	// Todos
	mux.HandleFunc("/todos", app.handleTodos)     // GET list, POST create
	mux.HandleFunc("/todos/", app.handleTodoByID) // PATCH update, DELETE delete

	addr := ":8080"
	log.Printf("starting server on %s (cluster=%s mode=%s)", addr, clusterName, mode)
	log.Fatal(http.ListenAndServe(addr, logMiddleware(mux)))
}

func connectDB(dsn string) *sql.DB {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("failed to open db:", err)
	}

	// reasonable pool settings for a small service
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		log.Fatal("failed to ping db:", err)
	}

	log.Println("✅ connected to MySQL")
	return db
}

func ensureTables(db *sql.DB) error {
	_, err := db.Exec(`
CREATE TABLE IF NOT EXISTS todos (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  title VARCHAR(255) NOT NULL,
  done BOOLEAN NOT NULL DEFAULT FALSE,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);`)
	if err != nil {
		return err
	}
	log.Println("✅ ensured table hello.todos exists (via DSN database)")
	return nil
}

func (a *App) handleRoot(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = rootTmpl.Execute(w, struct {
		ClusterName string
		Mode        string
	}{
		ClusterName: a.ClusterName,
		Mode:        a.Mode,
	})
}

func (a *App) handleHealth(w http.ResponseWriter, r *http.Request) {
	if err := a.DB.Ping(); err != nil {
		http.Error(w, "db unhealthy", http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (a *App) handleTodos(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		// ✅ Mirrored traffic should not duplicate writes:
		// shadow cluster receives POST but does NOT persist.
		if a.Mode == "shadow" {
			w.WriteHeader(http.StatusNoContent) // 204
			return
		}

		var req CreateTodoRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		req.Title = strings.TrimSpace(req.Title)
		if req.Title == "" {
			http.Error(w, "title required", http.StatusBadRequest)
			return
		}

		res, err := a.DB.Exec(`INSERT INTO todos(title, done) VALUES (?, ?)`, req.Title, false)
		if err != nil {
			http.Error(w, "db insert failed", http.StatusInternalServerError)
			return
		}
		id, _ := res.LastInsertId()

		t, err := getTodo(a.DB, id)
		if err != nil {
			log.Printf("db read failed (id=%d): %v", id, err)
			http.Error(w, "db read failed", http.StatusInternalServerError)
			return
		}

		writeJSON(w, http.StatusCreated, t)

	case http.MethodGet:
		todos, err := listTodos(a.DB)
		if err != nil {
			http.Error(w, "db query failed", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, todos)

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (a *App) handleTodoByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r.URL.Path, "/todos/")
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodPatch:
		if a.Mode == "shadow" {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		var req UpdateTodoRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		if req.Title == nil && req.Done == nil {
			http.Error(w, "nothing to update", http.StatusBadRequest)
			return
		}

		q := "UPDATE todos SET "
		args := []any{}
		sep := ""

		if req.Title != nil {
			title := strings.TrimSpace(*req.Title)
			if title == "" {
				http.Error(w, "title cannot be empty", http.StatusBadRequest)
				return
			}
			q += sep + "title = ?"
			args = append(args, title)
			sep = ", "
		}

		if req.Done != nil {
			q += sep + "done = ?"
			args = append(args, *req.Done)
			sep = ", "
		}

		q += " WHERE id = ?"
		args = append(args, id)

		res, err := a.DB.Exec(q, args...)
		if err != nil {
			http.Error(w, "db update failed", http.StatusInternalServerError)
			return
		}
		aff, _ := res.RowsAffected()
		if aff == 0 {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}

		t, err := getTodo(a.DB, id)
		if err != nil {
			http.Error(w, "db read failed", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, t)

	case http.MethodDelete:
		if a.Mode == "shadow" {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		res, err := a.DB.Exec(`DELETE FROM todos WHERE id = ?`, id)
		if err != nil {
			http.Error(w, "db delete failed", http.StatusInternalServerError)
			return
		}
		aff, _ := res.RowsAffected()
		if aff == 0 {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func listTodos(db *sql.DB) ([]Todo, error) {
	rows, err := db.Query(`SELECT id, title, done, created_at FROM todos ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []Todo{}
	for rows.Next() {
		var t Todo
		var doneInt int
		var created time.Time

		if err := rows.Scan(&t.ID, &t.Title, &doneInt, &created); err != nil {
			return nil, err
		}
		t.Done = doneInt != 0
		t.CreatedAt = created
		out = append(out, t)
	}
	return out, nil
}

func getTodo(db *sql.DB, id int64) (Todo, error) {
	var t Todo
	var doneInt int
	var created time.Time

	err := db.QueryRow(`SELECT id, title, done, created_at FROM todos WHERE id = ?`, id).
		Scan(&t.ID, &t.Title, &doneInt, &created)
	if err != nil {
		return Todo{}, err
	}

	t.Done = doneInt != 0
	t.CreatedAt = created
	return t, nil
}

func parseID(path, prefix string) (int64, error) {
	if !strings.HasPrefix(path, prefix) {
		return 0, errors.New("bad prefix")
	}
	rest := strings.TrimPrefix(path, prefix)
	if rest == "" || strings.Contains(rest, "/") {
		return 0, errors.New("bad id")
	}
	id, err := strconv.ParseInt(rest, 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("bad id")
	}
	return id, nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func getenv(k, def string) string {
	v := os.Getenv(k)
	if v == "" {
		return def
	}
	return v
}

func logMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}
