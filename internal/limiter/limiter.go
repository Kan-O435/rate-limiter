package limiter

// Limiter defines rate limiting behavior
// key = clientID
type Limiter interface{
	Allow(key string) bool
}
