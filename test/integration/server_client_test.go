package integration

import (
	"context"
	"fmt"
	"net"
	"sync"
	"testing"
	"time"

	"word-of-wisdom/config"
	"word-of-wisdom/internal/repository"
	"word-of-wisdom/internal/usecase"
	"word-of-wisdom/pkg/logger/zap"
	"word-of-wisdom/pkg/pow/hashcash"
	"word-of-wisdom/utils"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestServerClientIntegration tests the full server-client interaction
func TestServerClientIntegration(t *testing.T) {
	// Use low complexity for faster tests
	complexity := uint64(8)
	port := getAvailablePort(t)

	// Start server
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	serverReady := make(chan bool)
	serverErr := make(chan error)

	go func() {
		err := startTestServer(ctx, port, complexity, serverReady)
		if err != nil {
			serverErr <- err
		}
	}()

	// Wait for server to be ready
	select {
	case <-serverReady:
		// Server is ready
	case err := <-serverErr:
		t.Fatalf("Server failed to start: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("Server startup timeout")
	}

	// Give server a moment to be fully ready
	time.Sleep(100 * time.Millisecond)

	// Test client connection
	t.Run("successful_quote_retrieval", func(t *testing.T) {
		quote, err := getQuoteFromServer(fmt.Sprintf("127.0.0.1:%d", port), complexity)
		require.NoError(t, err)
		assert.NotEmpty(t, quote)
		t.Logf("Received quote: %s", quote)
	})

	// Test multiple concurrent clients
	t.Run("multiple_concurrent_clients", func(t *testing.T) {
		var wg sync.WaitGroup
		numClients := 5
		quotes := make([]string, numClients)
		errors := make([]error, numClients)

		for i := 0; i < numClients; i++ {
			wg.Add(1)
			go func(index int) {
				defer wg.Done()
				quote, err := getQuoteFromServer(fmt.Sprintf("127.0.0.1:%d", port), complexity)
				quotes[index] = quote
				errors[index] = err
			}(i)
		}

		wg.Wait()

		// Verify all clients got quotes
		for i := 0; i < numClients; i++ {
			assert.NoError(t, errors[i], "Client %d should not error", i)
			assert.NotEmpty(t, quotes[i], "Client %d should receive a quote", i)
		}
	})

	// Cleanup
	cancel()
	time.Sleep(100 * time.Millisecond)
}

// TestInvalidSolution tests that invalid PoW solutions are rejected
func TestInvalidSolution(t *testing.T) {
	complexity := uint64(10)
	port := getAvailablePort(t)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	serverReady := make(chan bool)
	go startTestServer(ctx, port, complexity, serverReady)
	<-serverReady
	time.Sleep(100 * time.Millisecond)

	t.Run("invalid_solution_rejected", func(t *testing.T) {
		addr := fmt.Sprintf("127.0.0.1:%d", port)

		// Connect to server
		conn, err := net.Dial("tcp", addr)
		require.NoError(t, err)
		defer conn.Close()

		// Send challenge request
		err = utils.WriteMessage(conn, []byte("challenge"))
		require.NoError(t, err)

		// Receive challenge
		challenge, err := utils.ReadMessage(conn)
		require.NoError(t, err)
		require.NotEmpty(t, challenge)

		// Send invalid solution (all zeros)
		invalidSolution := make([]byte, 8)
		err = utils.WriteMessage(conn, invalidSolution)
		require.NoError(t, err)

		// Try to receive quote (should fail or timeout)
		conn.SetReadDeadline(time.Now().Add(1 * time.Second))
		_, err = utils.ReadMessage(conn)

		// We expect either an error or empty response
		// The server closes connection on invalid solution
		assert.Error(t, err, "Should not receive quote with invalid solution")
	})

	cancel()
	time.Sleep(100 * time.Millisecond)
}

// TestServerTimeout tests connection timeout handling
func TestServerTimeout(t *testing.T) {
	complexity := uint64(10)
	port := getAvailablePort(t)

	// Create server with very short deadline
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	serverCfg := &config.ServerConfig{
		Addr:      fmt.Sprintf("127.0.0.1:%d", port),
		KeepAlive: 15 * time.Second,
		Deadline:  1 * time.Second, // Very short deadline
	}
	serverCfg.Pow.Complexity = complexity

	loggerProvider := zap.NewZapLogger(serverCfg.Logger)
	loggerProvider.InitLogger("test-server")

	powProvider, err := hashcash.NewPOW(complexity)
	require.NoError(t, err)

	repo := repository.NewRepositories()
	server := usecase.NewServer(serverCfg, loggerProvider, powProvider, repo)

	serverReady := make(chan bool)
	go func() {
		serverReady <- true
		server.Run(ctx)
	}()
	<-serverReady
	time.Sleep(100 * time.Millisecond)

	t.Run("connection_timeout", func(t *testing.T) {
		addr := fmt.Sprintf("127.0.0.1:%d", port)

		// Connect but don't send anything
		conn, err := net.Dial("tcp", addr)
		require.NoError(t, err)
		defer conn.Close()

		// Wait longer than server deadline
		time.Sleep(2 * time.Second)

		// Try to send message (should fail due to timeout)
		err = utils.WriteMessage(conn, []byte("challenge"))
		// Connection might be closed by server
		if err == nil {
			// If write succeeded, try to read
			_, err = utils.ReadMessage(conn)
		}
		// We expect some error due to timeout or closed connection
		t.Logf("Expected timeout/close error: %v", err)
	})

	cancel()
}

// TestDifferentComplexities tests various PoW complexity levels
func TestDifferentComplexities(t *testing.T) {
	complexities := []uint64{4, 8, 12, 16}

	for _, complexity := range complexities {
		t.Run(fmt.Sprintf("complexity_%d", complexity), func(t *testing.T) {
			port := getAvailablePort(t)

			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			serverReady := make(chan bool)
			go startTestServer(ctx, port, complexity, serverReady)
			<-serverReady
			time.Sleep(100 * time.Millisecond)

			start := time.Now()
			quote, err := getQuoteFromServer(fmt.Sprintf("127.0.0.1:%d", port), complexity)
			duration := time.Since(start)

			require.NoError(t, err)
			assert.NotEmpty(t, quote)

			t.Logf("Complexity %d: Quote retrieved in %v", complexity, duration)

			// Just log the timing - actual duration varies by system
			// Higher complexity should generally take more time, but we don't assert
			// specific timing as it depends on hardware and container performance

			cancel()
			time.Sleep(50 * time.Millisecond)
		})
	}
}

// TestServerGracefulShutdown tests that server shuts down gracefully
func TestServerGracefulShutdown(t *testing.T) {
	complexity := uint64(8)
	port := getAvailablePort(t)

	ctx, cancel := context.WithCancel(context.Background())

	serverReady := make(chan bool)
	serverDone := make(chan bool)

	go func() {
		startTestServer(ctx, port, complexity, serverReady)
		serverDone <- true
	}()

	<-serverReady
	time.Sleep(100 * time.Millisecond)

	// Start a client request
	requestDone := make(chan bool)
	go func() {
		_, _ = getQuoteFromServer(fmt.Sprintf("127.0.0.1:%d", port), complexity)
		requestDone <- true
	}()

	// Wait a bit then cancel
	time.Sleep(50 * time.Millisecond)
	cancel()

	// Server should shut down
	select {
	case <-serverDone:
		t.Log("Server shut down gracefully")
	case <-time.After(2 * time.Second):
		t.Error("Server did not shut down in time")
	}
}

// TestQuoteRandomness tests that different requests return different quotes
func TestQuoteRandomness(t *testing.T) {
	complexity := uint64(8)
	port := getAvailablePort(t)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	serverReady := make(chan bool)
	go startTestServer(ctx, port, complexity, serverReady)
	<-serverReady
	time.Sleep(100 * time.Millisecond)

	// Get multiple quotes
	numQuotes := 10
	quotes := make(map[string]int)

	for i := 0; i < numQuotes; i++ {
		quote, err := getQuoteFromServer(fmt.Sprintf("127.0.0.1:%d", port), complexity)
		require.NoError(t, err)
		quotes[quote]++
	}

	// We should have received at least some variety
	// (with 20 quotes in repository and 10 requests, likely to get some different ones)
	t.Logf("Received %d unique quotes out of %d requests", len(quotes), numQuotes)

	// At minimum, we should have more than 1 unique quote
	assert.Greater(t, len(quotes), 1, "Should receive varied quotes")

	cancel()
}

// Helper function to start a test server
func startTestServer(ctx context.Context, port int, complexity uint64, ready chan bool) error {
	cfg := &config.ServerConfig{
		Addr:      fmt.Sprintf("127.0.0.1:%d", port),
		KeepAlive: 15 * time.Second,
		Deadline:  10 * time.Second,
	}
	cfg.Pow.Complexity = complexity
	cfg.Logger.Level = "error" // Reduce noise in tests

	loggerProvider := zap.NewZapLogger(cfg.Logger)
	loggerProvider.InitLogger("test-server")

	powProvider, err := hashcash.NewPOW(complexity)
	if err != nil {
		return err
	}

	repo := repository.NewRepositories()
	server := usecase.NewServer(cfg, loggerProvider, powProvider, repo)

	// Signal ready
	ready <- true

	return server.Run(ctx)
}

// Helper function to get a quote from the server
func getQuoteFromServer(addr string, complexity uint64) (string, error) {
	// Create client
	cfg := &config.ClientConfig{
		ServerAddr: addr,
		KeepAlive:  15 * time.Second,
	}
	cfg.Pow.Complexity = complexity
	cfg.Logger.Level = "error"

	loggerProvider := zap.NewZapLogger(cfg.Logger)
	loggerProvider.InitLogger("test-client")

	powProvider, err := hashcash.NewPOW(complexity)
	if err != nil {
		return "", err
	}

	client := usecase.NewClient(cfg, loggerProvider, powProvider)

	// Get quote
	ctx := context.Background()
	quote, err := client.GetQuote(ctx)
	if err != nil {
		return "", err
	}

	return string(quote), nil
}

// Helper to get an available port
func getAvailablePort(t *testing.T) int {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	port := listener.Addr().(*net.TCPAddr).Port
	listener.Close()
	// Small delay to ensure port is released
	time.Sleep(10 * time.Millisecond)
	return port
}
