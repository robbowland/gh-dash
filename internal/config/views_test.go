package config

import (
	"slices"
	"testing"
)

func TestViews(t *testing.T) {
	for _, c := range []struct {
		views []ViewType
		want  []ViewType
	}{
		{nil, []ViewType{NotificationsView, PRsView, IssuesView}},
		{[]ViewType{IssuesView, PRsView}, []ViewType{PRsView, IssuesView}},
		{[]ViewType{"nonsense"}, []ViewType{NotificationsView, PRsView, IssuesView}},
	} {
		cfg := Config{Defaults: Defaults{Views: c.views}}
		if got := cfg.Views(); !slices.Equal(got, c.want) {
			t.Errorf("views %v: got %v, want %v", c.views, got, c.want)
		}
	}
}
