package diff

import (
	"fmt"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/stretchr/testify/require"
)

func TestServersDiffPreservesOrderAndFirstRevisionMatch(t *testing.T) {
	base := openapi3.Servers{
		{URL: "z-deleted"},
		{URL: "shared", Description: "before"},
		{URL: "a-deleted"},
	}
	revision := openapi3.Servers{
		{URL: "z-added"},
		{URL: "shared", Description: "first"},
		{URL: "shared", Description: "second"},
		{URL: "a-added"},
		{URL: "z-added"},
	}

	res := getServersDiff(NewConfig(), &base, &revision)
	require.Equal(t, []string{"z-deleted", "a-deleted"}, res.Deleted)
	require.Equal(t, []string{"z-added", "a-added", "z-added"}, res.Added)
	require.Equal(t, "first", res.Modified["shared"].DescriptionDiff.To)
}

func BenchmarkServersDiff(b *testing.B) {
	for _, size := range []int{1, 4, 16, 64, 256, 1024} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			base, revision := make(openapi3.Servers, size), make(openapi3.Servers, size)
			for i := range base {
				url := fmt.Sprintf("https://server-%d.example.com", i)
				base[i] = &openapi3.Server{URL: url}
				revision[i] = &openapi3.Server{URL: url}
			}
			config := NewConfig()
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				getServersDiff(config, &base, &revision)
			}
		})
	}
}
