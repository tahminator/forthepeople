package main

import (
	"net/http"

	"github.com/tahminator/forthepeople/apps/eml/internal/config"
	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/parcel"
	"github.com/tahminator/forthepeople/apps/eml/internal/parcel/dhl"
	"github.com/tahminator/forthepeople/apps/eml/internal/parcel/fedex"
	"github.com/tahminator/forthepeople/apps/eml/internal/parcel/ups"
)

func newParcelProviders(cfg config.ParcelConfig) parcel.Providers {
	client := &http.Client{Timeout: parcelTimeout}
	providers := parcel.Providers{
		domain.PackageCarrierFedEx: nil,
		domain.PackageCarrierUPS:   nil,
		domain.PackageCarrierDHL:   nil,
	}

	if cfg.FedEx.Enabled() {
		providers[domain.PackageCarrierFedEx] = fedex.NewClient(client, cfg.FedEx.ID, cfg.FedEx.Secret)
	}

	if cfg.UPS.Enabled() {
		providers[domain.PackageCarrierUPS] = ups.NewClient(client, cfg.UPS.ID, cfg.UPS.Secret)
	}

	if !cfg.DHLKey.IsEmpty() {
		providers[domain.PackageCarrierDHL] = dhl.NewClient(client, cfg.DHLKey)
	}

	return providers
}
