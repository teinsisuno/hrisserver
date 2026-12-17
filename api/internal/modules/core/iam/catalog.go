package iam

import (
	"context"
	"net/http"

	"github.com/hris-majalengka/api/internal/httpx"
)

// catalogItem adalah satu resource izin beserta label dan jenis bitnya.
type catalogItem struct {
	Resource  string `json:"resource"`
	Engine    string `json:"engine"`
	Group     string `json:"group"`
	Label     string `json:"label"`
	Mode      string `json:"mode"`
	ActionBit string `json:"action_bit"`
	Sort      int    `json:"sort"`
}

// catalog membaca katalog izin, terurut untuk langsung ditampilkan.
func (h *handler) catalog(ctx context.Context) ([]catalogItem, error) {
	rows, err := h.deps.DB.QueryContext(ctx, `SELECT resource, engine, resource_group, label,
			mode, COALESCE(action_bit, ''), sort_order
		FROM permissions ORDER BY engine, sort_order, resource`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]catalogItem, 0, 128)
	for rows.Next() {
		var item catalogItem
		if err := rows.Scan(&item.Resource, &item.Engine, &item.Group, &item.Label,
			&item.Mode, &item.ActionBit, &item.Sort); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// listPermissions membalas katalog izin: daftar datar dan versi berkelompok
// (per engine + grup) supaya layar matriks tidak perlu menyusun ulang.
func (h *handler) listPermissions(w http.ResponseWriter, r *http.Request) {
	items, err := h.catalog(r.Context())
	if err != nil {
		h.fail(w, err, "Gagal membaca katalog izin.")
		return
	}

	type group struct {
		Engine string        `json:"engine"`
		Name   string        `json:"name"`
		Items  []catalogItem `json:"items"`
	}
	groups := make([]*group, 0, 16)
	index := map[string]*group{}
	for _, item := range items {
		key := item.Engine + "|" + item.Group
		found, ok := index[key]
		if !ok {
			found = &group{Engine: item.Engine, Name: item.Group, Items: make([]catalogItem, 0, 8)}
			index[key] = found
			groups = append(groups, found)
		}
		found.Items = append(found.Items, item)
	}

	httpx.Data(w, httpx.H{
		"items":  items,
		"groups": groups,
		"total":  len(items),
	})
}
