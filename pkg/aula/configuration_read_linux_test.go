//go:build linux

package aula

import (
	"encoding/binary"
	"strings"
	"testing"
)

type configurationReadFixture struct {
	sent    [][reportSize]byte
	reports [][reportSize]byte
}

func (f *configurationReadFixture) SetFeatureReport(report [reportSize]byte) error {
	f.sent = append(f.sent, report)
	return nil
}

func (f *configurationReadFixture) readFeatureReport() ([reportSize]byte, int, error) {
	report := f.reports[0]
	f.reports = f.reports[1:]
	return report, reportSize, nil
}

func TestReadConfigurationTableChecksum(t *testing.T) {
	data := [reportSize]byte{0, 1, 6: 1, 8: 1, 62: 0xaa, 63: 0x55}
	var extra [reportSize]byte
	for i := range extra {
		extra[i] = 0xff
	}
	var sum uint32
	for _, block := range [][reportSize]byte{data, extra} {
		for _, v := range block {
			sum += uint32(v)
		}
	}
	for _, valid := range []bool{true, false} {
		end := [reportSize]byte{4, 2, 0, 1}
		if valid {
			binary.LittleEndian.PutUint32(end[4:8], sum)
		}
		fixture := &configurationReadFixture{reports: [][reportSize]byte{{4, 0x16, 0, 1, 8: 1}, data, extra, end}}
		var result [reportSize]byte
		err := readConfigurationTable(fixture, 0x16, result[:])
		if valid && (err != nil || result != data) {
			t.Fatalf("read: %x, err: %v", result, err)
		}
		if !valid && (err == nil || !strings.Contains(err.Error(), "suma USB incorrecta")) {
			t.Fatalf("bad checksum accepted: %v", err)
		}
		if len(fixture.sent) != 2 || fixture.sent[0] != ([reportSize]byte{4, 0x16, 8: 1}) || fixture.sent[1] != ([reportSize]byte{4, 2}) {
			t.Fatalf("unexpected requests: %x", fixture.sent)
		}
	}
}
