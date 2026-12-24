package v1

// SetPoolCount 保留显式指定的连接池数量，包括禁用预建连接的 0。
func (c *ClientTransportConfig) SetPoolCount(count int) {
	c.PoolCount = count
	c.poolCountSet = true
}
