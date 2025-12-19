package main

import (
	"runtime"
	"strconv"
	"testing"
)

// benchmark 测试内存分配，map 预分配占位符与未分配的性能差异

func BenchmarkMapPreAlloc(b *testing.B) {
	b.ReportAllocs() // 报告内存分配
	m := make(map[string]string, 1024)
	for i := 0; i < b.N; i++ {
		m[strconv.Itoa(i)] = strconv.Itoa(i)
	}
}

func BenchmarkMapNoPreAlloc(b *testing.B) {
	b.ReportAllocs() // 报告内存分配
	m := make(map[string]string)
	for i := 0; i < b.N; i++ {
		m[strconv.Itoa(i)] = strconv.Itoa(i)
	}
}

// 模拟循环内创建 map (错误做法)
func BenchmarkMapInLoop(b *testing.B) {
	b.ReportAllocs()

	files := make([]int, b.N)
	nodes := make([]int, b.N)
	for i := range files {
		files[i] = i
		nodes[i] = i
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, file := range files {
			// ❌ 每次循环都创建 map
			m1 := make(map[int]struct{})
			m2 := make(map[int]struct{})
			m3 := make(map[int]struct{})

			for _, node := range nodes {
				m1[node] = struct{}{}
				m2[node] = struct{}{}
				m3[node] = struct{}{}
			}

			if _, ok := m1[file]; ok {
				// do something
			}
		}
	}
}

// benchmark 模拟循环外创建 map (正确做法)
func BenchmarkMapOutsideLoop(b *testing.B) {
	b.ReportAllocs()

	files := make([]int, b.N)
	nodes := make([]int, b.N)
	for i := range files {
		files[i] = i
		nodes[i] = i
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// ✅ 在 benchmark 循环外创建 map（只创建一次）
		m1 := make(map[int]struct{}, len(nodes))
		m2 := make(map[int]struct{}, len(nodes))
		m3 := make(map[int]struct{}, len(nodes))
		// 填充 map（只填充一次）
		for _, node := range nodes {
			m1[node] = struct{}{}
			m2[node] = struct{}{}
			m3[node] = struct{}{}
		}
		// ✅ 只做查找操作（不创建新 map）
		for _, file := range files {
			if _, ok := m1[file]; ok {
				// do something
			}
		}
	}
}

// 测试 GC 压力
func TestGCPressure(t *testing.T) {
	var m1, m2 runtime.MemStats

	// 测试循环内创建
	runtime.ReadMemStats(&m1)
	gcBefore := m1.NumGC

	for i := 0; i < 1000; i++ {
		for j := 0; j < 100; j++ {
			m := make(map[int]struct{})
			for k := 0; k < 100; k++ {
				m[k] = struct{}{}
			}
		}
	}

	runtime.ReadMemStats(&m2)
	gcAfter := m2.NumGC

	t.Logf("循环内创建 map:")
	t.Logf("  总分配: %v MB", (m2.TotalAlloc-m1.TotalAlloc)/1024/1024)
	t.Logf("  分配次数: %d", m2.Mallocs-m1.Mallocs)
	t.Logf("  GC 次数: %d", gcAfter-gcBefore)

	// 测试循环外创建
	runtime.GC()
	runtime.ReadMemStats(&m1)
	gcBefore = m1.NumGC

	for i := 0; i < 1000; i++ {
		m := make(map[int]struct{}, 100)
		for k := 0; k < 100; k++ {
			m[k] = struct{}{}
		}
		for j := 0; j < 100; j++ {
			if _, ok := m[j]; ok {
				// do something
			}
		}
	}

	runtime.ReadMemStats(&m2)
	gcAfter = m2.NumGC

	t.Logf("循环外创建 map:")
	t.Logf("  总分配: %v MB", (m2.TotalAlloc-m1.TotalAlloc)/1024/1024)
	t.Logf("  分配次数: %d", m2.Mallocs-m1.Mallocs)
	t.Logf("  GC 次数: %d", gcAfter-gcBefore)
}
