package store

import (
	"context"
	_ "embed"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("not found")

//go:embed schema.sql
var schema string

type Resource struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Author      string    `json:"author"`
	Type        string    `json:"type"`
	Subject     string    `json:"subject"`
	Level       string    `json:"level"`
	Year        int       `json:"year"`
	FileURL     string    `json:"file_url"`
	UploaderID  int64     `json:"uploader_id"`
	CreatedAt   time.Time `json:"created_at"`
}
type Store interface {
	Search(context.Context, string, string, string, string, int, int) ([]Resource, int, error)
	Get(context.Context, int64) (Resource, error)
	Create(context.Context, Resource) (Resource, error)
	Update(context.Context, int64, Resource) (Resource, error)
	Delete(context.Context, int64) error
	Favorite(context.Context, int64, int64, bool) error
	Favorites(context.Context, int64) ([]Resource, error)
	RecordView(context.Context, int64, int64) error
	History(context.Context, int64) ([]Resource, error)
	Stats(context.Context, int64) (map[string]int, error)
}
type Postgres struct{ Pool *pgxpool.Pool }

func Open(ctx context.Context, dsn string) (*Postgres, error) {
	p, e := pgxpool.New(ctx, dsn)
	if e != nil {
		return nil, e
	}
	if e = p.Ping(ctx); e != nil {
		p.Close()
		return nil, e
	}
	for _, statement := range strings.Split(schema, ";") {
		if strings.TrimSpace(statement) == "" {
			continue
		}
		if _, e = p.Exec(ctx, statement); e != nil {
			p.Close()
			return nil, e
		}
	}
	return &Postgres{p}, nil
}
func (p *Postgres) Close() { p.Pool.Close() }

const cols = `id,title,description,author,type,subject,level,year,file_url,uploader_id,created_at`

func scan(row pgx.Row) (Resource, error) {
	var r Resource
	e := row.Scan(&r.ID, &r.Title, &r.Description, &r.Author, &r.Type, &r.Subject, &r.Level, &r.Year, &r.FileURL, &r.UploaderID, &r.CreatedAt)
	if errors.Is(e, pgx.ErrNoRows) {
		return r, ErrNotFound
	}
	return r, e
}
func (p *Postgres) Search(c context.Context, q, t, s, l string, limit, offset int) ([]Resource, int, error) {
	filter := ` WHERE ($1='' OR title ILIKE '%'||$1||'%' OR author ILIKE '%'||$1||'%' OR description ILIKE '%'||$1||'%' OR subject ILIKE '%'||$1||'%') AND ($2='' OR type=$2) AND ($3='' OR subject=$3) AND ($4='' OR level=$4)`
	var total int
	e := p.Pool.QueryRow(c, `SELECT count(*) FROM resources`+filter, q, t, s, l).Scan(&total)
	if e != nil {
		return nil, 0, e
	}
	rows, e := p.Pool.Query(c, `SELECT `+cols+` FROM resources`+filter+` ORDER BY created_at DESC LIMIT $5 OFFSET $6`, q, t, s, l, limit, offset)
	if e != nil {
		return nil, 0, e
	}
	defer rows.Close()
	out := []Resource{}
	for rows.Next() {
		r, e := scan(rows)
		if e != nil {
			return nil, 0, e
		}
		out = append(out, r)
	}
	return out, total, rows.Err()
}
func (p *Postgres) Get(c context.Context, id int64) (Resource, error) {
	return scan(p.Pool.QueryRow(c, `SELECT `+cols+` FROM resources WHERE id=$1`, id))
}
func (p *Postgres) Create(c context.Context, r Resource) (Resource, error) {
	return scan(p.Pool.QueryRow(c, `INSERT INTO resources(title,description,author,type,subject,level,year,file_url,uploader_id) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING `+cols, r.Title, r.Description, r.Author, r.Type, r.Subject, r.Level, r.Year, r.FileURL, r.UploaderID))
}
func (p *Postgres) Update(c context.Context, id int64, r Resource) (Resource, error) {
	return scan(p.Pool.QueryRow(c, `UPDATE resources SET title=$2,description=$3,author=$4,type=$5,subject=$6,level=$7,year=$8,file_url=$9 WHERE id=$1 RETURNING `+cols, id, r.Title, r.Description, r.Author, r.Type, r.Subject, r.Level, r.Year, r.FileURL))
}
func (p *Postgres) Delete(c context.Context, id int64) error {
	tag, e := p.Pool.Exec(c, `DELETE FROM resources WHERE id=$1`, id)
	if e == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return e
}
func (p *Postgres) Favorite(c context.Context, u, r int64, on bool) error {
	if on {
		_, e := p.Pool.Exec(c, `INSERT INTO favorites(user_id,resource_id) VALUES($1,$2) ON CONFLICT DO NOTHING`, u, r)
		return e
	}
	_, e := p.Pool.Exec(c, `DELETE FROM favorites WHERE user_id=$1 AND resource_id=$2`, u, r)
	return e
}
func (p *Postgres) Favorites(c context.Context, u int64) ([]Resource, error) {
	return p.related(c, `JOIN favorites x ON x.resource_id=r.id WHERE x.user_id=$1 ORDER BY x.created_at DESC`, u)
}
func (p *Postgres) RecordView(c context.Context, u, r int64) error {
	_, e := p.Pool.Exec(c, `INSERT INTO views(user_id,resource_id) VALUES($1,$2)`, u, r)
	return e
}
func (p *Postgres) History(c context.Context, u int64) ([]Resource, error) {
	return p.related(c, `JOIN (SELECT resource_id,max(viewed_at) seen FROM views WHERE user_id=$1 GROUP BY resource_id) x ON x.resource_id=r.id ORDER BY x.seen DESC`, u)
}
func (p *Postgres) related(c context.Context, join string, u int64) ([]Resource, error) {
	rows, e := p.Pool.Query(c, `SELECT `+cols+` FROM resources r `+join, u)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []Resource{}
	for rows.Next() {
		r, e := scan(rows)
		if e != nil {
			return nil, e
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
func (p *Postgres) Stats(c context.Context, id int64) (map[string]int, error) {
	var n int
	e := p.Pool.QueryRow(c, `SELECT count(*) FROM views WHERE resource_id IN (SELECT id FROM resources WHERE uploader_id=$1)`, id).Scan(&n)
	return map[string]int{"consultations": n}, e
}
