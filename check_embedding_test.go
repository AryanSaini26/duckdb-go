package duckdb

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func BenchmarkEmbeddingAppender(b *testing.B) {
	c, db, conn, a := prepareAppender(b, appenderTypeDefault, "CREATE TABLE test (id BIGINT, embedding FLOAT[768])")
	defer cleanupAppender(b, c, db, conn, a)

	var rows [256][768]float32
	for i := range rows {
		for j := range rows[i] {
			rows[i][j] = float32(i + j)
		}
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		if err := a.AppendRow(int64(i), rows[i%256][:]); err != nil {
			b.Fatal(err)
		}
	}
	if err := a.Flush(); err != nil {
		b.Fatal(err)
	}
	b.StopTimer()

	var n, bad int
	err := db.QueryRow("SELECT count(*), count(*) FILTER (WHERE list_sum(embedding) IS DISTINCT FROM 768*(id%256)+294528) FROM test").Scan(&n, &bad)
	require.NoError(b, err)
	require.Equal(b, b.N, n)
	require.Zero(b, bad)
}
