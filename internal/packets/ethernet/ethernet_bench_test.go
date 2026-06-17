package ethernet

import (
	"testing"
)

func BenchmarkNew(b *testing.B) {
	b.Run("IPv4", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, err := New(ipv4Frame)
			if err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("IPv6", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, err := New(ipv6Frame)
			if err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("VLAN", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, err := New(vlanFrame)
			if err != nil {
				b.Fatal(err)
			}
		}
	})
}

func BenchmarkSrc(b *testing.B) {
	frame4, _ := New(ipv4Frame)
	frame6, _ := New(ipv6Frame)
	frameVLAN, _ := New(vlanFrame)

	b.Run("IPv4", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, err := frame4.Src()
			if err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("IPv6", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, err := frame6.Src()
			if err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("VLAN", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, err := frameVLAN.Src()
			if err != nil {
				b.Fatal(err)
			}
		}
	})
}

func BenchmarkDest(b *testing.B) {
	frame4, _ := New(ipv4Frame)
	frame6, _ := New(ipv6Frame)
	frameVLAN, _ := New(vlanFrame)

	b.Run("IPv4", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, err := frame4.Dest()
			if err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("IPv6", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, err := frame6.Dest()
			if err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("VLAN", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, err := frameVLAN.Dest()
			if err != nil {
				b.Fatal(err)
			}
		}
	})
}

func BenchmarkBytes(b *testing.B) {
	frame4, _ := New(ipv4Frame)
	frame6, _ := New(ipv6Frame)
	frameVLAN, _ := New(vlanFrame)

	b.Run("IPv4", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = frame4.Bytes()
		}
	})

	b.Run("IPv6", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = frame6.Bytes()
		}
	})

	b.Run("VLAN", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = frameVLAN.Bytes()
		}
	})
}

func BenchmarkEtherType(b *testing.B) {
	frame4, _ := New(ipv4Frame)
	frame6, _ := New(ipv6Frame)
	frameVLAN, _ := New(vlanFrame)

	b.Run("IPv4", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, err := frame4.EtherType()
			if err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("IPv6", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, err := frame6.EtherType()
			if err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("VLAN", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, err := frameVLAN.EtherType()
			if err != nil {
				b.Fatal(err)
			}
		}
	})
}

func BenchmarkPayload(b *testing.B) {
	frame4, _ := New(ipv4Frame)
	frame6, _ := New(ipv6Frame)
	frameVLAN, _ := New(vlanFrame)

	b.Run("IPv4", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, err := frame4.Payload()
			if err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("IPv6", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, err := frame6.Payload()
			if err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("VLAN", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, err := frameVLAN.Payload()
			if err != nil {
				b.Fatal(err)
			}
		}
	})
}

func BenchmarkIsVLAN(b *testing.B) {
	frame4, _ := New(ipv4Frame)
	frameVLAN, _ := New(vlanFrame)

	b.Run("Non-VLAN", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = frame4.IsVLAN()
		}
	})

	b.Run("VLAN", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = frameVLAN.IsVLAN()
		}
	})
}

func BenchmarkVLANID(b *testing.B) {
	frameVLAN, _ := New(vlanFrame)

	b.Run("VLAN", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, err := frameVLAN.VLANID()
			if err != nil {
				b.Fatal(err)
			}
		}
	})
}

func BenchmarkIsIPv4(b *testing.B) {
	frame4, _ := New(ipv4Frame)
	frame6, _ := New(ipv6Frame)
	frameVLAN, _ := New(vlanFrame)

	b.Run("IPv4", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = frame4.IsIPv4()
		}
	})

	b.Run("IPv6", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = frame6.IsIPv4()
		}
	})

	b.Run("VLAN-IPv4", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = frameVLAN.IsIPv4()
		}
	})
}

func BenchmarkIsIPv6(b *testing.B) {
	frame4, _ := New(ipv4Frame)
	frame6, _ := New(ipv6Frame)

	b.Run("IPv4", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = frame4.IsIPv6()
		}
	})

	b.Run("IPv6", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = frame6.IsIPv6()
		}
	})
}
