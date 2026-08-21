package service

import (
	"sort"

	"assetmgmt/internal/model"
)

type CategoryStat struct {
	CategoryID   string `json:"category_id"`
	CategoryName string `json:"category_name"`
	Count        int    `json:"count"`
	TotalValue   int64  `json:"total_value"`
}

type StatusStat struct {
	Status string `json:"status"`
	Count  int    `json:"count"`
}

type AllocationStat struct {
	Allocated int `json:"allocated"`
	Overdue   int `json:"overdue"`
	Returned  int `json:"returned"`
	Total     int `json:"total"`
}

type LocationStat struct {
	Location   string `json:"location"`
	Count      int    `json:"count"`
	TotalValue int64  `json:"total_value"`
}

type DepartmentStat struct {
	Department string `json:"department"`
	AllocCount int    `json:"alloc_count"`
	Overdue    int    `json:"overdue"`
}

type Overview struct {
	AssetCount      int              `json:"asset_count"`
	AssetTotal      int64            `json:"asset_total"`
	CategoryStats   []CategoryStat   `json:"category_stats"`
	StatusStats     []StatusStat     `json:"status_stats"`
	LocationStats   []LocationStat   `json:"location_stats"`
	DepartmentStats []DepartmentStat `json:"department_stats"`
	Allocation      AllocationStat   `json:"allocation"`
}

func (s *Service) Overview() (*Overview, error) {
	assets := s.store.ListAssets()
	allocs := s.store.ListAllocations()

	catMap := map[string]*CategoryStat{}
	statusMap := map[string]*StatusStat{}
	locMap := map[string]*LocationStat{}
	deptMap := map[string]*DepartmentStat{}
	var total int64
	for _, a := range assets {
		total += a.Price
		cs, ok := catMap[a.CategoryID]
		if !ok {
			cs = &CategoryStat{CategoryID: a.CategoryID}
			if c, err := s.store.GetCategory(a.CategoryID); err == nil {
				cs.CategoryName = c.Name
			}
			catMap[a.CategoryID] = cs
		}
		cs.Count++
		cs.TotalValue += a.Price

		ss, ok := statusMap[a.Status]
		if !ok {
			ss = &StatusStat{Status: a.Status}
			statusMap[a.Status] = ss
		}
		ss.Count++

		if a.Location != "" {
			ls, ok := locMap[a.Location]
			if !ok {
				ls = &LocationStat{Location: a.Location}
				locMap[a.Location] = ls
			}
			ls.Count++
			ls.TotalValue += a.Price
		}
	}

	overview := &Overview{
		AssetCount: len(assets),
		AssetTotal: total,
		Allocation: AllocationStat{Total: len(allocs)},
	}
	for _, cs := range catMap {
		overview.CategoryStats = append(overview.CategoryStats, *cs)
	}
	for _, ss := range statusMap {
		overview.StatusStats = append(overview.StatusStats, *ss)
	}
	for _, ls := range locMap {
		overview.LocationStats = append(overview.LocationStats, *ls)
	}
	for _, al := range allocs {
		switch al.Status {
		case model.AllocAllocated:
			overview.Allocation.Allocated++
		case model.AllocOverdue:
			overview.Allocation.Overdue++
		case model.AllocReturned:
			overview.Allocation.Returned++
		}
		ds, ok := deptMap[al.Department]
		if !ok {
			ds = &DepartmentStat{Department: al.Department}
			if ds.Department == "" {
				ds.Department = "未分配"
			}
			deptMap[al.Department] = ds
		}
		ds.AllocCount++
		if al.Status == model.AllocOverdue {
			ds.Overdue++
		}
	}
	for _, ds := range deptMap {
		overview.DepartmentStats = append(overview.DepartmentStats, *ds)
	}
	sort.Slice(overview.CategoryStats, func(i, j int) bool {
		return overview.CategoryStats[i].Count > overview.CategoryStats[j].Count
	})
	sort.Slice(overview.LocationStats, func(i, j int) bool {
		return overview.LocationStats[i].Count > overview.LocationStats[j].Count
	})
	sort.Slice(overview.DepartmentStats, func(i, j int) bool {
		return overview.DepartmentStats[i].AllocCount > overview.DepartmentStats[j].AllocCount
	})
	return overview, nil
}
