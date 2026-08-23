package fenceguard

import "fmt"

// CompareTokens 按全局序号比较两个栅栏令牌（较大者更新）。
func CompareTokens(a, b FencingToken) int {
	if a.GlobalSeq > b.GlobalSeq {
		return 1
	}
	if a.GlobalSeq < b.GlobalSeq {
		return -1
	}
	if a.Epoch > b.Epoch {
		return 1
	}
	if a.Epoch < b.Epoch {
		return -1
	}
	return 0
}

// TokenNewer 判断 a 是否严格新于 b。
func TokenNewer(a, b FencingToken) bool {
	return CompareTokens(a, b) > 0
}

// TokenValidForEpoch 检查令牌是否匹配资源当前纪元。
func TokenValidForEpoch(tok FencingToken, currentEpoch uint64) bool {
	if tok.Resource == "" {
		return false
	}
	return tok.Epoch >= currentEpoch
}

// FormatToken 返回可读的令牌表示。
func FormatToken(t FencingToken) string {
	return fmt.Sprintf("%s#e%d:g%d", t.Resource, t.Epoch, t.GlobalSeq)
}

// issueToken 分配新栅栏令牌。
func (g *Guard) issueToken(resource string) FencingToken {
	seq := g.epochs.nextGlobal()
	epoch := g.epochs.bumpResource(resource)
	return FencingToken{GlobalSeq: seq, Epoch: epoch, Resource: resource}
}
