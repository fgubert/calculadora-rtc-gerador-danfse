package service

import (
	"encoding/xml"
	"testing"

	"danfse-service/internal/domain/models"
)

func TestApresentadorDanfse_CSTcClassTrib_PorLeiaute(t *testing.T) {
	for name, trib := range map[string]string{
		"1.01 nested": `<gIBSCBS><CST>200</CST><cClassTrib>200052</cClassTrib></gIBSCBS>`,
		"1.02 flat":   `<CST>200</CST><cClassTrib>200052</cClassTrib>`,
	} {
		t.Run(name, func(t *testing.T) {
			var nota models.NFSe
			doc := `<NFSe xmlns="http://www.sped.fazenda.gov.br/nfse"><infNFSe><IBSCBS/><DPS><infDPS><IBSCBS><valores><trib>` +
				trib + `</trib></valores></IBSCBS></infDPS></DPS></infNFSe></NFSe>`
			if err := xml.Unmarshal([]byte(doc), &nota); err != nil {
				t.Fatal(err)
			}
			got := NovoServicoApresentacaoDanfse().Apresentar(nota).Tributacoes.IBSCBS.CSTcClassTrib
			if got != "200 / 200052" {
				t.Fatalf("CSTcClassTrib = %q, want %q", got, "200 / 200052")
			}
		})
	}
}
