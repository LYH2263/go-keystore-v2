package ttl
import "time"
func Expired(now, exp time.Time) bool { return now.Before(exp) }
