package hashcash

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewPOW(t *testing.T) {
	tests := []struct {
		name       string
		complexity uint64
		wantErr    bool
		errType    error
	}{
		{
			name:       "valid complexity minimum",
			complexity: 1,
			wantErr:    false,
		},
		{
			name:       "valid complexity medium",
			complexity: 10,
			wantErr:    false,
		},
		{
			name:       "valid complexity maximum",
			complexity: maxTargetBits,
			wantErr:    false,
		},
		{
			name:       "invalid complexity zero",
			complexity: 0,
			wantErr:    true,
			errType:    ErrInvalidComplexity,
		},
		{
			name:       "invalid complexity too high",
			complexity: maxTargetBits + 1,
			wantErr:    true,
			errType:    ErrInvalidComplexity,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pow, err := NewPOW(tt.complexity)
			if tt.wantErr {
				assert.Error(t, err)
				assert.ErrorIs(t, err, tt.errType)
				assert.Nil(t, pow)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, pow)
				assert.Equal(t, tt.complexity, pow.complexity)
			}
		})
	}
}

func TestChallenge(t *testing.T) {
	pow, err := NewPOW(10)
	require.NoError(t, err)

	// Test challenge generation
	challenge := pow.Challenge()
	assert.NotNil(t, challenge)
	assert.Equal(t, defaultTokenSize, len(challenge))

	// Test that target is encoded correctly in first 8 bytes
	target := binary.BigEndian.Uint64(challenge[:8])
	expectedTarget := uint64(1) << (64 - 10)
	assert.Equal(t, expectedTarget, target)

	// Test that multiple challenges are different (randomness)
	challenge2 := pow.Challenge()
	assert.NotEqual(t, challenge, challenge2, "Challenges should be random")
}

func TestVerify(t *testing.T) {
	pow, err := NewPOW(10)
	require.NoError(t, err)

	tests := []struct {
		name      string
		challenge []byte
		solution  []byte
		wantErr   error
	}{
		{
			name:      "invalid challenge length",
			challenge: []byte{1, 2, 3},
			solution:  make([]byte, defaultNonceSize),
			wantErr:   ErrInvalidChallenge,
		},
		{
			name:      "invalid solution length",
			challenge: make([]byte, defaultTokenSize),
			solution:  []byte{1, 2, 3},
			wantErr:   ErrInvalidSolution,
		},
		{
			name:      "invalid solution (doesn't verify)",
			challenge: pow.Challenge(),
			solution:  make([]byte, defaultNonceSize), // all zeros won't verify
			wantErr:   ErrUnverified,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := pow.Verify(tt.challenge, tt.solution)
			assert.Error(t, err)
			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestSolve(t *testing.T) {
	// Use low complexity for faster tests
	pow, err := NewPOW(8)
	require.NoError(t, err)

	t.Run("solve valid challenge", func(t *testing.T) {
		challenge := pow.Challenge()
		solution := pow.Solve(challenge)

		assert.NotNil(t, solution)
		assert.Equal(t, defaultNonceSize, len(solution))

		// Verify that the solution is valid
		err := pow.Verify(challenge, solution)
		assert.NoError(t, err)
	})

	t.Run("solve invalid challenge", func(t *testing.T) {
		invalidChallenge := []byte{1, 2, 3} // wrong length
		solution := pow.Solve(invalidChallenge)
		assert.Nil(t, solution)
	})
}

func TestHashFunction(t *testing.T) {
	data := []byte("test data")
	nonce := []byte("nonce123")

	h1 := hash(data, nonce)
	h2 := hash(data, nonce)

	// Hash should be deterministic
	assert.Equal(t, h1, h2)

	// Hash should be 32 bytes (SHA256)
	assert.Equal(t, sha256.Size, len(h1))

	// Different nonce should produce different hash
	nonce2 := []byte("nonce456")
	h3 := hash(data, nonce2)
	assert.NotEqual(t, h1, h3)
}

func TestVerifyFunction(t *testing.T) {
	// Create a token with very low difficulty
	token := make([]byte, defaultTokenSize)
	// Set target to a high value (easy to beat)
	target := uint64(0xFFFFFFFFFFFFFFFF)
	binary.BigEndian.PutUint64(token[:8], target)

	nonce := make([]byte, defaultNonceSize)
	binary.BigEndian.PutUint64(nonce, 0)

	// This should verify because the hash will be less than the very high target
	result := verify(token, nonce)
	assert.True(t, result)
}

func TestSolveFunction(t *testing.T) {
	// Create a token with very low difficulty for fast solving
	token := make([]byte, defaultTokenSize)
	// Set target for about 8 bits of work
	target := uint64(1) << (64 - 8)
	binary.BigEndian.PutUint64(token[:8], target)

	solution := solve(token)
	assert.NotNil(t, solution)
	assert.Equal(t, defaultNonceSize, len(solution))

	// Verify the solution works
	assert.True(t, verify(token, solution))
}

func TestIntegrationFullCycle(t *testing.T) {
	complexities := []uint64{4, 8, 12}

	for _, complexity := range complexities {
		t.Run(t.Name()+"_complexity_"+string(rune(complexity+'0')), func(t *testing.T) {
			// Create PoW instance
			pow, err := NewPOW(complexity)
			require.NoError(t, err)

			// Generate challenge
			challenge := pow.Challenge()
			require.NotNil(t, challenge)
			require.Equal(t, defaultTokenSize, len(challenge))

			// Solve challenge
			solution := pow.Solve(challenge)
			require.NotNil(t, solution)
			require.Equal(t, defaultNonceSize, len(solution))

			// Verify solution
			err = pow.Verify(challenge, solution)
			assert.NoError(t, err)

			// Verify that wrong solution fails
			wrongSolution := make([]byte, defaultNonceSize)
			// Fill with non-zero values to ensure it's different from the real solution
			for i := range wrongSolution {
				wrongSolution[i] = 0xFF
			}
			err = pow.Verify(challenge, wrongSolution)
			assert.Error(t, err)
		})
	}
}

func TestConcurrentChallenges(t *testing.T) {
	pow, err := NewPOW(10)
	require.NoError(t, err)

	// Generate multiple challenges concurrently
	challenges := make([][]byte, 10)
	done := make(chan bool, 10)

	for i := 0; i < 10; i++ {
		go func(index int) {
			challenges[index] = pow.Challenge()
			done <- true
		}(i)
	}

	// Wait for all to complete
	for i := 0; i < 10; i++ {
		<-done
	}

	// All challenges should be valid and different
	for i := 0; i < 10; i++ {
		assert.Equal(t, defaultTokenSize, len(challenges[i]))
		for j := i + 1; j < 10; j++ {
			assert.NotEqual(t, challenges[i], challenges[j], "Challenges %d and %d should be different", i, j)
		}
	}
}

func TestHashComparison(t *testing.T) {
	tests := []struct {
		name     string
		hash     []byte
		target   []byte
		expected bool
	}{
		{
			name:     "hash less than target",
			hash:     []byte{0x00, 0x01},
			target:   []byte{0x00, 0x02},
			expected: true,
		},
		{
			name:     "hash equal to target",
			hash:     []byte{0x00, 0x01},
			target:   []byte{0x00, 0x01},
			expected: false,
		},
		{
			name:     "hash greater than target",
			hash:     []byte{0x00, 0x02},
			target:   []byte{0x00, 0x01},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := bytes.Compare(tt.hash, tt.target) < 0
			assert.Equal(t, tt.expected, result)
		})
	}
}

func BenchmarkChallenge(b *testing.B) {
	pow, _ := NewPOW(20)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		pow.Challenge()
	}
}

func BenchmarkVerify(b *testing.B) {
	pow, _ := NewPOW(20)
	challenge := pow.Challenge()
	solution := pow.Solve(challenge)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		pow.Verify(challenge, solution)
	}
}

func BenchmarkSolveComplexity10(b *testing.B) {
	pow, _ := NewPOW(10)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		challenge := pow.Challenge()
		pow.Solve(challenge)
	}
}

func BenchmarkSolveComplexity16(b *testing.B) {
	pow, _ := NewPOW(16)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		challenge := pow.Challenge()
		pow.Solve(challenge)
	}
}
