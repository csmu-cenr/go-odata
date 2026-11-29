package odataClient

// OData constants used in FileMaker Pro
// Used here to make it easy to swap the dollar signs in or out.
// When they are no longer required by FileMaker Pro.
const (
	COMMA               = `,`
	COUNT               = `$count`
	CROSSJOIN           = `$crossjoin`
	DEQUOTE             = `dequote`
	DOUBLE_SINGLE_QUOTE = `''`
	ESCAPE              = `escape`
	EXPAND              = `$expand`
	FALSE               = `false`
	FILTER              = `$filter`
	FORMAT              = `$format`
	ID                  = `id`
	LEFT_BRACKET        = `(`
	NEXTLINK            = `$nextLink`
	METADATA            = `$metadata`
	ODATAETAG           = `$odataetag`           // not supported yet. Will facilitate extraction of @odata.etag
	ODATAEDITLINK       = `$odataeditlink`       // not required or supported by FileMaker. Added to facilitate extraction of @odata.editLink
	ODATAID             = `$odataid`             // not required or supported by FileMaker. Added to facilitate extraction of @odata.id
	ODATANAVIGATIONLINK = `$odatanavigationlink` // not supported yet. Will facilitate extraction of @odata.navigationLink
	ODATAREADLINK       = `$odatareadlink`       // not supported yet. Will facilitate extraction of @odata.readLink
	ORDERBY             = `$orderby`
	NOTHING             = ``
	REF                 = `$ref`
	RIGHT_BRACKET       = `)`
	SPACE               = ` `
	SELECT              = `$select`
	SINGLE_DOUBLE_QUOTE = `"`
	SKIP                = `$skip`
	QUOTE               = `quote`
	QUOTED              = `quoted`
	TIMEOUT             = `timeout`
	TOP                 = `$top`
	TRUE                = `true`
	UNEXPECTED_ERROR    = `unexpected error`
	VALUE               = `$value`
)
