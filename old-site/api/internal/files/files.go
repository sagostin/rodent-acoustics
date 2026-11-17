// Package files — the agreement PDF shipped with the project. The seed
// runs on first boot and copies it into the uploads directory so the
// `/terms` "Agreement PDF" link resolves out of the box. Operators can
// replace the file in /admin/files whenever they like; the file
// referenced by `terms.agreementPdfUrl` is what the public site serves.
package files

import (
	_ "embed"
)

//go:embed agreement.pdf
var AgreementPDF []byte
