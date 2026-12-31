package main

import "testing"

type Particle struct {
	X, Y, Z    float32
	VX, VY, VZ float32
	Color      uint32
}

type SoA struct {
	X, Y, Z    []float32
	VX, VY, VZ []float32
	Color      []uint32
}

const particlesCount = 10_000_000

func newParticles(n int) []Particle {
	particles := make([]Particle, n)
	for i := range particles {
		particles[i].X = float32(i % 1000)
		particles[i].Y = float32(i % 500)
		particles[i].Z = float32(i % 250)
		particles[i].VX = 0.01
		particles[i].VY = 0.02
		particles[i].VZ = 0.03
		particles[i].Color = uint32(i)
	}
	return particles
}

func newSoA(n int) SoA {
	data := SoA{
		X: make([]float32, n), Y: make([]float32, n), Z: make([]float32, n),
		VX: make([]float32, n), VY: make([]float32, n), VZ: make([]float32, n),
		Color: make([]uint32, n),
	}
	for i := 0; i < n; i++ {
		data.X[i] = float32(i % 1000)
		data.Y[i] = float32(i % 500)
		data.Z[i] = float32(i % 250)
		data.VX[i] = 0.01
		data.VY[i] = 0.02
		data.VZ[i] = 0.03
		data.Color[i] = uint32(i)
	}
	return data
}

func updateAoS(particles []Particle) {
	for i := range particles {
		particles[i].X += particles[i].VX
		particles[i].Y += particles[i].VY
		particles[i].Z += particles[i].VZ
	}
}

func updateSoA(data *SoA) {
	for i := range data.X {
		data.X[i] += data.VX[i]
		data.Y[i] += data.VY[i]
		data.Z[i] += data.VZ[i]
	}
}

func BenchmarkAoS(b *testing.B) {
	particles := newParticles(particlesCount)
	b.ReportMetric(float64(particlesCount), "particles")
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		updateAoS(particles)
	}
}

func BenchmarkSoA(b *testing.B) {
	data := newSoA(particlesCount)
	b.ReportMetric(float64(particlesCount), "particles")
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		updateSoA(&data)
	}
}
