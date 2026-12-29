package main

// Local integration tests only, with simulated accounts.
func protect(b []byte, enc bool) ([]byte, error) { return b, nil }
func openPC()                                    {}
func problem(msg string)                         { panic(msg) }
func testLocal(ip string) bool                   { return ip == "127.0.0.1" }
func install() bool                              { return true }
func obsClosed() bool                            { return true }
func phoneIP() string                            { return "127.0.0.1" }
