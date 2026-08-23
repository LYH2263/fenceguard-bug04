// Package fenceguard 实现分布式栅栏令牌与锁续期防护。
//
// 每次成功加锁分配单调递增的纪元与栅栏令牌；续期仅延长租约而不提升纪元；
// 存储侧通过 CheckWrite 拒绝过期持有者的写入。支持过期持有者检测与审计。
//
// 能力概览：
//   - Acquire / Release：加锁与释放
//   - Renew：在持有有效令牌时续期
//   - CheckWrite：存储侧栅栏校验
//   - DetectStale：检测过期或已被取代的持有者
package fenceguard
