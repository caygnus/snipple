package hybridsearch

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/samber/lo"
)

type Mode string

const (
	ModeKeyword   Mode = "keyword"
	ModeEmbedding Mode = "embedding"
	ModeHybrid    Mode = "hybrid"
)

const (
	defaultPool = 50
	defaultK    = 60
	maxTerms    = 32
)

var (
	ErrLimit      = errors.New("hybridsearch: limit must be positive")
	ErrNoVector   = errors.New("hybridsearch: embedding mode needs a vector")
	ErrMode       = errors.New("hybridsearch: unknown mode")
	ErrSchema     = errors.New("hybridsearch: schema is missing a name")
	ErrCondParams = errors.New("hybridsearch: condition placeholders do not match its args")
)

type Schema struct {
	Docs     string
	ID       string
	Owner    string
	TSV      string
	Sort     string
	Vecs     string
	VecDoc   string
	VecOwner string
	Vec      string
	TSConfig string
	DocScope string
}

type Cond struct {
	SQL  string
	Args []any
}

type Query struct {
	Mode   Mode
	Text   string
	Vector []float32
	Owner  any
	Where  []Cond
	Limit  int
	Pool   int
	K      int
}

type plan struct {
	terms  []string
	vecPos int
	conds  []string
	pool   int
	k      int
	limit  int
}

func Terms(text string) []string {
	text = strings.ReplaceAll(strings.ToValidUTF8(text, ""), "\x00", "")

	return lo.Slice(strings.Fields(text), 0, maxTerms)
}

func (s Schema) Build(q Query) (sql string, args []any, err error) {
	if err := s.validate(q); err != nil {
		return "", nil, err
	}

	p := plan{pool: lo.Ternary(q.Pool > 0, q.Pool, defaultPool), k: lo.Ternary(q.K > 0, q.K, defaultK), limit: q.Limit}
	args = []any{q.Owner}
	if q.Mode != ModeEmbedding {
		p.terms = Terms(q.Text)
		args = append(args, lo.Map(p.terms, func(t string, _ int) any { return t })...)
	}
	useVec := q.Mode != ModeKeyword && len(q.Vector) > 0
	if useVec {
		args = append(args, vectorLiteral(q.Vector))
		p.vecPos = len(args)
	}
	conds, condArgs, err := numberConds(q.Where, len(args))
	if err != nil {
		return "", nil, err
	}
	p.conds = conds
	args = append(args, condArgs...)

	switch {
	case q.Mode == ModeEmbedding:
		return s.vectorSelect(p), args, nil
	case !useVec:
		return s.keywordSelect(p), args, nil
	default:
		return s.fuse(p), args, nil
	}
}

func (s Schema) validate(q Query) error {
	if !lo.Contains([]Mode{ModeKeyword, ModeEmbedding, ModeHybrid}, q.Mode) {
		return fmt.Errorf("%w: %q", ErrMode, q.Mode)
	}
	if q.Limit <= 0 {
		return ErrLimit
	}
	if q.Mode == ModeEmbedding && len(q.Vector) == 0 {
		return ErrNoVector
	}
	required := []string{s.Docs, s.ID, s.Owner, s.TSV, s.Sort, s.TSConfig}
	if q.Mode != ModeKeyword {
		required = append(required, s.Vecs, s.VecDoc, s.VecOwner, s.Vec)
	}
	if lo.Contains(required, "") {
		return ErrSchema
	}

	return nil
}

func vectorLiteral(v []float32) string {
	parts := lo.Map(v, func(f float32, _ int) string { return fmt.Sprint(f) })

	return "[" + strings.Join(parts, ",") + "]"
}

func Where(conds []Cond) (sql string, args []any, err error) {
	numbered, args, err := numberConds(conds, 0)

	return strings.Join(numbered, " and "), args, err
}

func numberConds(conds []Cond, base int) (numbered []string, args []any, err error) {
	for _, c := range conds {
		cond, err := numberCond(c, base+len(args))
		if err != nil {
			return nil, nil, err
		}
		numbered = append(numbered, "("+cond+")")
		args = append(args, c.Args...)
	}

	return numbered, args, nil
}

func numberCond(c Cond, base int) (string, error) {
	if strings.Count(c.SQL, "?") != len(c.Args) {
		return "", fmt.Errorf("%w: %q", ErrCondParams, c.SQL)
	}
	var b strings.Builder
	n := base
	for _, r := range c.SQL {
		if r != '?' {
			b.WriteRune(r)

			continue
		}
		n++
		b.WriteString("$" + strconv.Itoa(n))
	}

	return b.String(), nil
}

func (s Schema) tsquery(terms []string) string {
	cfg := "'" + strings.ReplaceAll(s.TSConfig, "'", "''") + "'"
	parts := lo.Map(terms, func(_ string, i int) string {
		return "plainto_tsquery(" + cfg + ", $" + strconv.Itoa(i+2) + ")"
	})

	return strings.Join(parts, " || ")
}

func (s Schema) filters(conds []string) string {
	where := []string{"d." + s.Owner + " = $1"}
	if s.DocScope != "" {
		where = append(where, "("+s.DocScope+")")
	}
	where = append(where, conds...)

	return strings.Join(where, " and ")
}

func (s Schema) keywordFrom(terms, conds []string) string {
	return s.Docs + " d, (select " + s.tsquery(terms) + " as q) q where d." + s.TSV + " @@ q.q and " + s.filters(conds)
}

func (s Schema) keywordOrder() string {
	return "ts_rank_cd(d." + s.TSV + ", q.q) desc, d." + s.Sort + " desc"
}

func (s Schema) vectorFrom(conds []string) string {
	return s.Vecs + " v join " + s.Docs + " d on d." + s.ID + " = v." + s.VecDoc +
		" where v." + s.VecOwner + " = $1 and " + s.filters(conds)
}

func (s Schema) vectorOrder(vecPos int) string {
	return "v." + s.Vec + " <=> $" + strconv.Itoa(vecPos) + "::vector"
}

func (s Schema) keywordSelect(p plan) string {
	limit := " limit " + strconv.Itoa(p.limit)
	if len(p.terms) == 0 {
		return "select d." + s.ID + " as id, 0::float8 as score from " + s.Docs + " d where d." + s.Owner + " = $1 and false" + limit
	}

	return "select d." + s.ID + " as id, ts_rank_cd(d." + s.TSV + ", q.q)::float8 as score from " + s.keywordFrom(p.terms, p.conds) +
		" order by " + s.keywordOrder() + limit
}

func (s Schema) vectorSelect(p plan) string {
	order := s.vectorOrder(p.vecPos)

	return "select d." + s.ID + " as id, (1 - (" + order + "))::float8 as score from " + s.vectorFrom(p.conds) +
		" order by " + order + " limit " + strconv.Itoa(p.limit)
}

func (s Schema) fuse(p plan) string {
	pool := " limit " + strconv.Itoa(p.pool) + ")"
	ctes := []string{}
	sources := []string{}
	if len(p.terms) > 0 {
		ctes = append(ctes, "kw as (select d."+s.ID+" as id, row_number() over (order by "+s.keywordOrder()+") as r from "+
			s.keywordFrom(p.terms, p.conds)+" order by "+s.keywordOrder()+pool)
		sources = append(sources, "select id, r from kw")
	}
	order := s.vectorOrder(p.vecPos)
	ctes = append(ctes, "vec as (select d."+s.ID+" as id, row_number() over (order by "+order+") as r from "+
		s.vectorFrom(p.conds)+" order by "+order+pool)
	sources = append(sources, "select id, r from vec")

	return "with " + strings.Join(ctes, ", ") +
		" select id, sum(1.0 / (" + strconv.Itoa(p.k) + " + r))::float8 as score from (" + strings.Join(sources, " union all ") + ") m" +
		" group by id order by score desc, id limit " + strconv.Itoa(p.limit)
}
