package mathtex

import "encoding/binary"

func os2Heights(b []byte) (upem uint16, sx int16, ok bool) {
	if len(b) < 12 {
		return 0, 0, false
	}
	n := int(binary.BigEndian.Uint16(b[4:6]))
	var os2, head uint32
	for i := 0; i < n; i++ {
		off := 12 + i*16
		if off+16 > len(b) {
			return 0, 0, false
		}
		tag := string(b[off : off+4])
		table := binary.BigEndian.Uint32(b[off+8 : off+12])
		switch tag {
		case "OS/2":
			os2 = table
		case "head":
			head = table
		}
	}
	if os2 == 0 || head == 0 || int(head)+20 > len(b) || int(os2)+88 > len(b) {
		return 0, 0, false
	}
	upem = binary.BigEndian.Uint16(b[head+18 : head+20])
	sx = int16(binary.BigEndian.Uint16(b[os2+86 : os2+88]))
	return upem, sx, sx > 0 && upem > 0
}
