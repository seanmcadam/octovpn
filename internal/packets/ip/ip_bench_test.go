package ip

import (
	"testing"
)

func BenchmarkNew(b *testing.B) {
	b.Run("IPv4", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, err := New(ipv4Packet)
			if err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("IPv6", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, err := New(ipv6Packet)
			if err != nil {
				b.Fatal(err)
			}
		}
	})
}

func BenchmarkSrc(b *testing.B) {
	pkt4, _ := New(ipv4Packet)
	pkt6, _ := New(ipv6Packet)

	b.Run("IPv4", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, err := pkt4.Src()
			if err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("IPv6", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, err := pkt6.Src()
			if err != nil {
				b.Fatal(err)
			}
		}
	})
}

func BenchmarkDest(b *testing.B) {
	pkt4, _ := New(ipv4Packet)
	pkt6, _ := New(ipv6Packet)

	b.Run("IPv4", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, err := pkt4.Dest()
			if err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("IPv6", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, err := pkt6.Dest()
			if err != nil {
				b.Fatal(err)
			}
		}
	})
}

func BenchmarkBytes(b *testing.B) {
	pkt4, _ := New(ipv4Packet)
	pkt6, _ := New(ipv6Packet)

	b.Run("IPv4", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = pkt4.Bytes()
		}
	})

	b.Run("IPv6", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = pkt6.Bytes()
		}
	})
}

func BenchmarkProtocol(b *testing.B) {
	pkt4, _ := New(ipv4Packet)
	pkt6, _ := New(ipv6Packet)

	b.Run("IPv4", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, err := pkt4.Protocol()
			if err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("IPv6", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, err := pkt6.Protocol()
			if err != nil {
				b.Fatal(err)
			}
		}
	})
}

func BenchmarkPayload(b *testing.B) {
	pkt4, _ := New(ipv4Packet)
	pkt6, _ := New(ipv6Packet)

	b.Run("IPv4", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, err := pkt4.Payload()
			if err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("IPv6", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, err := pkt6.Payload()
			if err != nil {
				b.Fatal(err)
			}
		}
	})
}
