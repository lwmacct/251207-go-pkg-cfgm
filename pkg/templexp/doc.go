// Package templexp provides read-only variable interpolation for configuration
// strings.
//
// The syntax follows the interpolation subset used by Docker Compose. It
// supports ${VAR}, default and alternate values with nested interpolation in
// words, required values, and $$ escaping. The required operators do not accept
// custom messages. It does not execute commands or support assignment operators.
//
// Callers provide a [LookupFunc], so interpolation is independent of process
// environment state. Pass os.LookupEnv when environment variables are the
// desired source.
package templexp
