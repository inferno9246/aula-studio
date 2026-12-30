//go:build linux

package aula

import (
	"context"
	"fmt"
	"time"

	"github.com/google/gousb"
)

// goUSBTransport implements Transport using gousb (libusb).
type goUSBTransport struct {
	ctx  *gousb.Context
	dev  *gousb.Device
	cfg  *gousb.Config
	intf *gousb.Interface

	// LCD interface 2 — claimed lazily.
	lcdIntf *gousb.Interface
	lcdOut  *gousb.OutEndpoint
	lcdIn   *gousb.InEndpoint
}

func openTransport() (Transport, error) {
	ctx := gousb.NewContext()

	dev, err := ctx.OpenDeviceWithVIDPID(VendorID, ProductID)
	if err != nil {
		ctx.Close()
		return nil, fmt.Errorf("opening device: %w", err)
	}
	if dev == nil {
		ctx.Close()
		return nil, fmt.Errorf("keyboard not found (VID=%04x PID=%04x)", VendorID, ProductID)
	}

	activeConfig, err := dev.ActiveConfigNum()
	if err != nil {
		dev.Close()
		ctx.Close()
		return nil, fmt.Errorf("reading active USB configuration: %w", err)
	}
	if activeConfig != 1 {
		dev.Close()
		ctx.Close()
		return nil, fmt.Errorf("unexpected active USB configuration %d, want 1", activeConfig)
	}

	// gousb's Config detaches every kernel driver when auto-detach is enabled.
	// Open the active configuration first so only the claimed interface is detached.
	cfg, err := dev.Config(activeConfig)
	if err != nil {
		dev.Close()
		ctx.Close()
		return nil, fmt.Errorf("getting config: %w", err)
	}
	if err := dev.SetAutoDetach(true); err != nil {
		cfg.Close()
		dev.Close()
		ctx.Close()
		return nil, fmt.Errorf("setting auto-detach: %w", err)
	}

	intf, err := cfg.Interface(InterfaceID, 0)
	if err != nil {
		cfg.Close()
		dev.Close()
		ctx.Close()
		return nil, fmt.Errorf("claiming interface %d: %w", InterfaceID, err)
	}

	return &goUSBTransport{
		ctx:  ctx,
		dev:  dev,
		cfg:  cfg,
		intf: intf,
	}, nil
}

func (t *goUSBTransport) SetFeatureReport(data [reportSize]byte) error {
	_, err := t.dev.Control(
		reqTypeOut,
		reqSetReport,
		featureReportType,
		uint16(InterfaceID),
		data[:],
	)
	if err != nil {
		return fmt.Errorf("SET_REPORT: %w", err)
	}
	return nil
}

func (t *goUSBTransport) GetFeatureReport() ([reportSize]byte, error) {
	buf, _, err := t.readFeatureReport()
	return buf, err
}

func (t *goUSBTransport) readFeatureReport() ([reportSize]byte, int, error) {
	var buf [reportSize]byte
	n, err := t.dev.Control(
		reqTypeIn,
		reqGetReport,
		featureReportType,
		uint16(InterfaceID),
		buf[:],
	)
	if err != nil {
		return buf, n, fmt.Errorf("GET_REPORT: %w", err)
	}
	return buf, n, nil
}

func (t *goUSBTransport) InitLCD() error {
	if t.lcdOut != nil {
		return nil
	}

	intf, err := t.cfg.Interface(lcdInterfaceID, 0)
	if err != nil {
		return fmt.Errorf("claiming interface %d: %w", lcdInterfaceID, err)
	}

	outEP, err := intf.OutEndpoint(lcdOutEP)
	if err != nil {
		intf.Close()
		return fmt.Errorf("OUT endpoint %d: %w", lcdOutEP, err)
	}

	inEP, err := intf.InEndpoint(lcdInEP)
	if err != nil {
		intf.Close()
		return fmt.Errorf("IN endpoint %d: %w", lcdInEP, err)
	}

	t.lcdIntf = intf
	t.lcdOut = outEP
	t.lcdIn = inEP
	t.dev.ControlTimeout = 1500 * time.Millisecond
	return nil
}

func (t *goUSBTransport) WriteLCDPage(data []byte) error {
	ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer cancel()
	n, err := t.lcdOut.WriteContext(ctx, data)
	if err == nil && n != len(data) {
		return fmt.Errorf("incomplete LCD page: %d of %d bytes", n, len(data))
	}
	return err
}

func (t *goUSBTransport) ReadLCDAck() ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	buf := make([]byte, 64)
	n, err := t.lcdIn.ReadContext(ctx, buf)
	if err != nil {
		return nil, err
	}
	return buf[:n], nil
}

func (t *goUSBTransport) Close() {
	if t.lcdIntf != nil {
		t.lcdIntf.Close()
	}
	if t.intf != nil {
		t.intf.Close()
	}
	if t.cfg != nil {
		t.cfg.Close()
	}
	if t.dev != nil {
		t.dev.Close()
	}
	if t.ctx != nil {
		t.ctx.Close()
	}
}
