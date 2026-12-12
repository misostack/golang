package main

import (
	"testing"
)

// 1. Không pre-allocate: Go phải liên tục cấp phát lại và copy mảng
func BenchmarkAppendNoPrealloc(b *testing.B) {
	for i := 0; i < b.N; i++ {
		var s []int
		for j := 0; j < size; j++ {
			s = append(s, j)
		}
	}
}

// 2. Pre-allocate với len=0, cap=size và dùng append
func BenchmarkAppendPrealloc(b *testing.B) {
	for i := 0; i < b.N; i++ {
		s := make([]int, 0, size)
		for j := 0; j < size; j++ {
			s = append(s, j)
		}
	}
}

// 3. Pre-allocate với len=size và gán trực tiếp qua index
func BenchmarkIndexPrealloc(b *testing.B) {
	for i := 0; i < b.N; i++ {
		s := make([]int, size)
		for j := 0; j < size; j++ {
			s[j] = j
		}
	}
}
