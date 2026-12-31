package mgc

import "time"

// Uygulama ekranda değilken çekirdek seyrek çalışır: her yoklama telefonun işlemcisini ve Wi-Fi'ını uyandırır.
// İki taraf da kendi yokladığı aralığa göre beklediği için cihazların aynı kipte olması gerekmez.

var ( // sınamalar kısaltır
	pingEvery = 8 * time.Second
	pingQuiet = 25 * time.Second
)

// setQuiet arayüzün ekranda olup olmadığını bildirir.
func (c *Core) setQuiet(q bool) {
	c.mu.Lock()
	was := c.quiet
	c.quiet = q
	if was != q {
		// Aralık değişirken hemen yoklanır, yoksa eski kısa süre yeni uzun aralık dolmadan biter
		for _, k := range c.conns {
			if !q {
				k.tc.SetReadDeadline(time.Now().Add(3 * pingEvery))
			}
			k.pingAt = time.Now()
			k.send(Msg{T: "ping"})
		}
	}
	if was && !q {
		c.retry = map[string]*retryState{}
		c.pokeL()
	}
	c.mu.Unlock()
	if was && !q {
		c.touch()
		c.announce()
		c.syncScan()
	}
}

// pokeL seyrek çalışan döngüleri hemen uyandırır.
func (c *Core) pokeL() {
	close(c.poke)
	c.poke = make(chan struct{})
}

func (c *Core) poked() <-chan struct{} {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.poke
}

func (c *Core) isQuiet() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.quiet
}

// silence karşı taraftan ses çıkmadan bağlantının ne kadar yaşayacağıdır.
func (c *Core) silence() time.Duration {
	if c.isQuiet() {
		return 3 * pingQuiet
	}
	return 3 * pingEvery
}

// pingGap aktarım sürerken ve uygulama ekrandayken kısadır, kopma çabuk anlaşılır.
func (c *Core) pingGap() time.Duration {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.quiet {
		return pingEvery
	}
	for _, t := range c.transfers {
		if t.State == "active" {
			return pingEvery
		}
	}
	return pingQuiet
}
