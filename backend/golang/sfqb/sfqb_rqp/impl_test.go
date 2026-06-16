package sfqb_rqp

import (
	"testing"

	"github.com/Masterminds/squirrel"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jwm1rr0rb10/libraries/backend/golang/sfqb"
)

func TestReplaceFilterValue(t *testing.T) {
	cases := []struct {
		title    string
		name     string
		value    interface{}
		newValue interface{}
	}{
		{
			title:    "string to string",
			name:     "foo",
			value:    "bar",
			newValue: "buzz",
		},
		{
			title:    "string to int",
			name:     "foo",
			value:    100,
			newValue: "buzz",
		},
		{
			title:    "bool to string",
			name:     "foo",
			value:    true,
			newValue: "buzz",
		},
		{
			title:    "float64 to int",
			name:     "foo",
			value:    100.34,
			newValue: 100,
		},
	}

	for _, c := range cases {
		t.Run(c.title, func(t *testing.T) {
			fltrs := New()
			fltrs.AddFilter(sfqb.NewFilterField(c.name, sfqb.EQ, c.value))
			filter, err := fltrs.GetFilter(c.name)
			require.NoError(t, err)
			assert.Equal(t, c.value, filter.Value)

			fltrs.ReplaceFilterValue(c.name, c.newValue)
			filter, err = fltrs.GetFilter(c.name)
			require.NoError(t, err)
			assert.Equal(t, c.newValue, filter.Value)
		})
	}
}

func TestAddOrFields(t *testing.T) {
	fltrs := New()
	fltrs.AddOrFields(sfqb.NewFilterField("foo", sfqb.EQ, "bar"))
	assert.Equal(t, 1, len(fltrs.AllFilters()))
	assert.Equal(t, "foo = ?", fltrs.Where())

	fltrs2 := New()
	fltrs2.AddOrFields(
		sfqb.NewFilterField("foo", sfqb.EQ, "bar"),
		sfqb.NewFilterField("foo1", sfqb.EQ, "bar1"),
	)
	assert.Equal(t, 2, len(fltrs2.AllFilters()))
	assert.Equal(t, "(foo = ? OR foo1 = ?)", fltrs2.Where())
}

func TestCustomWhere(t *testing.T) {
	cond := squirrel.And{
		squirrel.Eq{"foo": "bar"},
		squirrel.Or{
			squirrel.Eq{"foo1": "bar1"},
			squirrel.Eq{"foo2": "bar2"},
		},
		squirrel.Or{
			squirrel.Eq{"foo1": "bar1"},
			squirrel.Eq{"foo2": "bar2"},
		},
	}

	fltrs := New()
	fltrs.AddFilter(sfqb.NewFilterField("ffff", sfqb.EQ, "aaaa"))

	err := fltrs.SetCustomWhere(cond)
	require.NoError(t, err)

	assert.Equal(t, "(foo = ? AND (foo1 = ? OR foo2 = ?) AND (foo1 = ? OR foo2 = ?))", fltrs.Where())
	assert.Equal(t, []interface{}{"bar", "bar1", "bar2", "bar1", "bar2"}, fltrs.Args())
}

func TestQueryBuilding(t *testing.T) {
	t.Run("filters only and", func(t *testing.T) {
		fltrs := New()
		fltrs.AddFilter(sfqb.NewFilterField("foo", sfqb.EQ, "bar"))
		fltrs.AddFilter(sfqb.NewFilterField("buz", sfqb.EQ, "baz"))

		assert.Equal(t, "foo = ? AND buz = ?", fltrs.Where())
		assert.Equal(t, []interface{}{"bar", "baz"}, fltrs.Args())
	})

	t.Run("custom where", func(t *testing.T) {
		fltrs := New()
		err := fltrs.SetCustomWhere(squirrel.And{
			squirrel.Eq{"foo": "bar"},
			squirrel.Eq{"buz": "baz"},
		})
		require.NoError(t, err)

		assert.Equal(t, "(foo = ? AND buz = ?)", fltrs.Where())
		assert.Equal(t, []interface{}{"bar", "baz"}, fltrs.Args())
	})

	t.Run("filters and or", func(t *testing.T) {
		fltrs := New()
		fltrs.AddOrFields(
			sfqb.NewFilterField("foo", sfqb.EQ, "bar"),
			sfqb.NewFilterField("buz", sfqb.EQ, "baz"),
		)

		assert.Equal(t, "(foo = ? OR buz = ?)", fltrs.Where())
		assert.Equal(t, []interface{}{"bar", "baz"}, fltrs.Args())
	})

	t.Run("sorts limit offset", func(t *testing.T) {
		fltrs := New()
		fltrs.AddFilter(sfqb.NewFilterField("foo", sfqb.EQ, "bar"))
		fltrs.AddSortBy("foo", false)
		fltrs.AddSortBy("bar", true)
		fltrs.SetLimit(10)
		fltrs.SetOffset(20)

		assert.Equal(t, "foo, bar DESC", fltrs.Order())
		assert.Equal(t, 10, fltrs.Limit())
		assert.Equal(t, 20, fltrs.Offset())
	})

	t.Run("raw filter", func(t *testing.T) {
		fltrs := New()
		fltrs.AddFilter(sfqb.NewFilterField("foo", sfqb.EQ, "bar"))
		fltrs.AddRawFilter("yakzupzup=123")

		assert.Contains(t, fltrs.Where(), "foo = ?")
		assert.Contains(t, fltrs.Where(), "yakzupzup=123")
	})
}

func TestStringDebugFormat(t *testing.T) {
	fltrs := New()
	fltrs.AddFilter(sfqb.NewFilterField("foo", sfqb.EQ, "bar"))
	fltrs.SetSearch(sfqb.NewSearch("look", "title", "description"))

	output := fltrs.String()
	assert.Contains(t, output, "WHERE: foo = ?")
	assert.Contains(t, output, "Args: [bar]")
	assert.Contains(t, output, "SEARCH: term=look")
}
