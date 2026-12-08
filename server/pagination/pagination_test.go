package pagination

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFromQueryValues(t *testing.T) {
	t.Run("defaults", func(t *testing.T) {
		p := FromQueryValues("", "")
		assert.Equal(t, 1, p.Page)
		assert.Equal(t, DefaultPageSize, p.PageSize)
		assert.Equal(t, 0, p.Offset)
	})

	t.Run("caps page size", func(t *testing.T) {
		p := FromQueryValues("2", "500")
		assert.Equal(t, 2, p.Page)
		assert.Equal(t, MaxPageSize, p.PageSize)
		assert.Equal(t, MaxPageSize, p.Offset)
	})
}