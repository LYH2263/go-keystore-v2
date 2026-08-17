package ttl_test
import ("testing"; "time"; "github.com/LYH2263/go-keystore-v2/internal/ttl")
func TestNotExpiredYet(t *testing.T) {
	now := time.Unix(100,0); exp := time.Unix(200,0)
	if ttl.Expired(now, exp) { t.Fatal("should not expire") }
}
