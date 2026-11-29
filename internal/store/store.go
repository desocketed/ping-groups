// Package store persists groups and every role the bot created, as one JSON
// file replaced atomically on each change. It is not safe for concurrent use.
package store

import (
	"encoding/json"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"

	"github.com/disgoorg/snowflake/v2"

	"ping-groups/internal/group"
)

type state struct {
	Groups map[string]group.Group  `json:"groups"`
	Roles  map[string]snowflake.ID `json:"roles"` // role -> guild
}

type Store struct {
	path string
	s    state
}

// Open loads path; a missing file is an empty store.
func Open(path string) (*Store, error) {
	st := &Store{path: path, s: state{Groups: map[string]group.Group{}, Roles: map[string]snowflake.ID{}}}
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return st, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(b, &st.s); err != nil {
		return nil, err
	}
	return st, nil
}

func key(id snowflake.ID) string { return strconv.FormatUint(uint64(id), 10) }

// Groups returns all groups sorted by end time.
func (st *Store) Groups() []group.Group {
	gs := slices.Collect(maps.Values(st.s.Groups))
	slices.SortFunc(gs, func(a, b group.Group) int { return a.EndsAt.Compare(b.EndsAt) })
	return gs
}

func (st *Store) Group(role snowflake.ID) (group.Group, bool) {
	g, ok := st.s.Groups[key(role)]
	return g, ok
}

// Roles returns every stored role and its guild.
func (st *Store) Roles() map[snowflake.ID]snowflake.ID {
	out := make(map[snowflake.ID]snowflake.ID, len(st.s.Roles))
	for r, g := range st.s.Roles {
		id, _ := snowflake.Parse(r)
		out[id] = g
	}
	return out
}

func (st *Store) PutGroup(g group.Group) error {
	st.s.Groups[key(g.Role)] = g
	return st.save()
}

// AddRole records a role the bot created, before anything else can fail.
func (st *Store) AddRole(guild, role snowflake.ID) error {
	st.s.Roles[key(role)] = guild
	return st.save()
}

// DropGroup drops a group but keeps its role for the orphan sweep.
func (st *Store) DropGroup(role snowflake.ID) error {
	delete(st.s.Groups, key(role))
	return st.save()
}

// Forget drops a role and its group.
func (st *Store) Forget(role snowflake.ID) error {
	delete(st.s.Groups, key(role))
	delete(st.s.Roles, key(role))
	return st.save()
}

func (st *Store) save() error {
	b, err := json.MarshalIndent(st.s, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(st.path), ".state-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err := f.Write(b); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), st.path)
}
