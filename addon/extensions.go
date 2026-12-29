package addon

import (
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/i18n"
	"github.com/invopop/gobl/pkg/here"
)

// ExtKeyOperator identifies the e-invoice operator ("intermediator") that
// serves a party's e-invoice address.
const ExtKeyOperator cbc.Key = "fi-finvoice-operator"

// ExtKeyDocumentType marks an invoice that asks again for a debt already
// invoiced, which GOBL has no invoice type for.
const ExtKeyDocumentType cbc.Key = "fi-finvoice-document-type"

// Values of ExtKeyDocumentType, the Finvoice codes of the SPY code list.
const (
	DocumentTypeCollectionNote cbc.Code = "INV05"
	DocumentTypeReminder       cbc.Code = "INV08"
)

var extensions = []*cbc.Definition{
	{
		Key:     ExtKeyOperator,
		Pattern: `^[A-Za-z0-9]{2,35}$`,
		Name: i18n.String{
			i18n.EN: "Finnish e-invoice operator",
			i18n.FI: "Verkkolaskuoperaattori",
		},
		Desc: i18n.String{
			i18n.EN: here.Doc(`
				Identifier of the e-invoice operator (intermediator) that serves the
				party's e-invoice address, quoted alongside that address: an operator's
				own OVT code such as ~003700010001~, or a bank's BIC such as ~NDEAFIHH~.

				A Finnish e-invoice address may be registered with several operators, and
				the operator decides where an invoice is delivered. Set it on the party
				that receives the message, the customer or the supplier of a self-billed
				invoice, to have the Finvoice message routed to that operator:

				~~~js
				"customer": {
					"name": "Ostaja Oy",
					"endpoints": [
						{ "uri": "iso6523-actorid-upis::0216:003745678907" }
					],
					"ext": {
						"fi-finvoice-operator": "003700010001"
					}
				}
				~~~
			`),
		},
	},
	{
		Key: ExtKeyDocumentType,
		Name: i18n.String{
			i18n.EN: "Finvoice document type",
			i18n.FI: "Finvoice-laskutyyppi",
		},
		Desc: i18n.String{
			i18n.EN: here.Doc(`
				Finvoice type of a document that asks for a debt that may already have
				been invoiced. It is a standard invoice in GOBL, so check this extension
				in the invoice's ~tax.ext~ before booking it as a new purchase. Any other
				invoice goes without it.
			`),
		},
		Values: []*cbc.Definition{
			{
				Code: DocumentTypeCollectionNote,
				Name: i18n.String{
					i18n.EN: "Collection note",
					i18n.FI: "Perintälasku",
				},
			},
			{
				Code: DocumentTypeReminder,
				Name: i18n.String{
					i18n.EN: "Payment reminder",
					i18n.FI: "Huomautuslasku",
				},
			},
		},
	},
}
