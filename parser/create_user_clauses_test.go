package parser

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCreateUserClausesEnd(t *testing.T) {
	for _, sql := range []string{
		"CREATE USER u IDENTIFIED BY 'x'",
		"CREATE USER u HOST LOCAL, IP '10.0.0.1'",
		"CREATE USER u DEFAULT ROLE ALL EXCEPT r1, r2",
		"CREATE USER u IN local_directory",
	} {
		require.Equal(t, Pos(len(sql)), parseOneStmt(t, sql).End(), sql)
	}
}
