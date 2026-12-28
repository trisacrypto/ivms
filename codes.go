package ivms

import (
	"fmt"
	"slices"
)

// The code lists of IVMS 101.2023. Each is a string type whose values are the
// codes used on the wire. Decoding rejects a value that is not on the list,
// including an empty string and a code with the wrong case.

//===========================================================================
// Natural Person Name Type
//===========================================================================

// NaturalPersonNameTypeCode identifies the nature of a natural person's name.
type NaturalPersonNameTypeCode string

const (
	// NaturalPersonNameAlias is a name other than the legal name by which a
	// natural person is also known.
	NaturalPersonNameAlias NaturalPersonNameTypeCode = "ALIA"

	// NaturalPersonNameBirth is the name given to a natural person at birth.
	NaturalPersonNameBirth NaturalPersonNameTypeCode = "BIRT"

	// NaturalPersonNameMaiden is the original name of a natural person who has
	// changed their name after marriage.
	NaturalPersonNameMaiden NaturalPersonNameTypeCode = "MAID"

	// NaturalPersonNameLegal is the name that identifies a natural person for
	// legal, official, or administrative purposes.
	NaturalPersonNameLegal NaturalPersonNameTypeCode = "LEGL"

	// NaturalPersonNameMisc is a name that cannot otherwise be categorized, or
	// whose category the sender is unable to determine.
	NaturalPersonNameMisc NaturalPersonNameTypeCode = "MISC"
)

// naturalPersonNameTypeCodes is every value accepted when decoding.
var naturalPersonNameTypeCodes = []NaturalPersonNameTypeCode{
	NaturalPersonNameAlias,
	NaturalPersonNameBirth,
	NaturalPersonNameMaiden,
	NaturalPersonNameLegal,
	NaturalPersonNameMisc,
}

// UnmarshalText decodes a code, returning [ErrUnknownCode] if it is not valid.
func (c *NaturalPersonNameTypeCode) UnmarshalText(text []byte) error {
	return unmarshalCode(c, text, naturalPersonNameTypeCodes)
}

//===========================================================================
// Legal Person Name Type
//===========================================================================

// LegalPersonNameTypeCode identifies the nature of a legal person's name.
type LegalPersonNameTypeCode string

const (
	// LegalPersonNameLegal is the official name under which an organization is
	// registered.
	LegalPersonNameLegal LegalPersonNameTypeCode = "LEGL"

	// LegalPersonNameShort is the short name of the organization.
	LegalPersonNameShort LegalPersonNameTypeCode = "SHRT"

	// LegalPersonNameTrading is a name used by a business for commercial
	// purposes, which may differ from its registered legal name.
	LegalPersonNameTrading LegalPersonNameTypeCode = "TRAD"
)

// legalPersonNameTypeCodes is every value accepted when decoding.
var legalPersonNameTypeCodes = []LegalPersonNameTypeCode{
	LegalPersonNameLegal,
	LegalPersonNameShort,
	LegalPersonNameTrading,
}

// UnmarshalText decodes a code, returning [ErrUnknownCode] if it is not valid.
func (c *LegalPersonNameTypeCode) UnmarshalText(text []byte) error {
	return unmarshalCode(c, text, legalPersonNameTypeCodes)
}

//===========================================================================
// Address Type
//===========================================================================

// AddressTypeCode identifies the nature of an address.
type AddressTypeCode string

const (
	// AddressTypeHome is a residential address.
	AddressTypeHome AddressTypeCode = "HOME"

	// AddressTypeBusiness is a business address.
	AddressTypeBusiness AddressTypeCode = "BIZZ"

	// AddressTypeGeographic is an unspecified physical address suitable for
	// identifying a natural or legal person.
	AddressTypeGeographic AddressTypeCode = "GEOG"
)

// addressTypeCodes is every value accepted when decoding.
var addressTypeCodes = []AddressTypeCode{
	AddressTypeHome,
	AddressTypeBusiness,
	AddressTypeGeographic,
}

// UnmarshalText decodes a code, returning [ErrUnknownCode] if it is not valid.
func (c *AddressTypeCode) UnmarshalText(text []byte) error {
	return unmarshalCode(c, text, addressTypeCodes)
}

//===========================================================================
// National Identifier Type
//===========================================================================

// NationalIdentifierTypeCode identifies the type of a national identifier.
type NationalIdentifierTypeCode string

const (
	// NationalIdentifierAlienRegistration is a number assigned by a government
	// agency to identify foreign nationals.
	NationalIdentifierAlienRegistration NationalIdentifierTypeCode = "ARNU"

	// NationalIdentifierPassport is a number assigned by a passport authority.
	NationalIdentifierPassport NationalIdentifierTypeCode = "CCPT"

	// NationalIdentifierRegistrationAuthority is the identifier of a legal
	// entity as maintained by a registration authority.
	NationalIdentifierRegistrationAuthority NationalIdentifierTypeCode = "RAID"

	// NationalIdentifierDriverLicense is a number assigned to a driver's
	// license.
	NationalIdentifierDriverLicense NationalIdentifierTypeCode = "DRLC"

	// NationalIdentifierForeignInvestment is a number assigned to a foreign
	// investor, other than the alien registration number.
	NationalIdentifierForeignInvestment NationalIdentifierTypeCode = "FIIN"

	// NationalIdentifierTax is a number assigned by a tax authority.
	NationalIdentifierTax NationalIdentifierTypeCode = "TXID"

	// NationalIdentifierSocialSecurity is a number assigned by a social
	// security agency.
	NationalIdentifierSocialSecurity NationalIdentifierTypeCode = "SOCS"

	// NationalIdentifierIdentityCard is a number assigned by a national
	// authority to an identity card.
	NationalIdentifierIdentityCard NationalIdentifierTypeCode = "IDCD"

	// NationalIdentifierLEI is a Legal Entity Identifier.
	NationalIdentifierLEI NationalIdentifierTypeCode = "LEIX"

	// NationalIdentifierMisc is an identifier that cannot otherwise be
	// categorized, or whose category the sender is unable to determine.
	NationalIdentifierMisc NationalIdentifierTypeCode = "MISC"
)

// nationalIdentifierTypeCodes is every value accepted when decoding.
var nationalIdentifierTypeCodes = []NationalIdentifierTypeCode{
	NationalIdentifierAlienRegistration,
	NationalIdentifierPassport,
	NationalIdentifierRegistrationAuthority,
	NationalIdentifierDriverLicense,
	NationalIdentifierForeignInvestment,
	NationalIdentifierTax,
	NationalIdentifierSocialSecurity,
	NationalIdentifierIdentityCard,
	NationalIdentifierLEI,
	NationalIdentifierMisc,
}

// UnmarshalText decodes a code, returning [ErrUnknownCode] if it is not valid.
func (c *NationalIdentifierTypeCode) UnmarshalText(text []byte) error {
	return unmarshalCode(c, text, nationalIdentifierTypeCodes)
}

//===========================================================================
// Transliteration Method
//===========================================================================

// TransliterationMethodCode identifies the national script from which text was
// transliterated to Latin script.
type TransliterationMethodCode string

const (
	// TransliterationArabic is Arabic (Arabic language), ISO 233-2:1993.
	TransliterationArabic TransliterationMethodCode = "arab"

	// TransliterationPersian is Arabic (Persian language), ISO 233-2:1999.
	TransliterationPersian TransliterationMethodCode = "aran"

	// TransliterationArmenian is Armenian, ISO 9985:1996.
	TransliterationArmenian TransliterationMethodCode = "armn"

	// TransliterationCyrillic is Cyrillic, ISO 9:1995.
	TransliterationCyrillic TransliterationMethodCode = "cyrl"

	// TransliterationDevanagari is Devanagari and related Indic scripts, ISO
	// 15919:2001.
	TransliterationDevanagari TransliterationMethodCode = "deva"

	// TransliterationGeorgian is Georgian, ISO 9984:1996.
	TransliterationGeorgian TransliterationMethodCode = "geor"

	// TransliterationGreek is Greek, ISO 843:1997.
	TransliterationGreek TransliterationMethodCode = "grek"

	// TransliterationHan is Han (Hanzi, Kanji, Hanja), ISO 7098:2015.
	TransliterationHan TransliterationMethodCode = "hani"

	// TransliterationHebrew is Hebrew, ISO 259-2:1994.
	TransliterationHebrew TransliterationMethodCode = "hebr"

	// TransliterationKana is Kana, ISO 3602:1989.
	TransliterationKana TransliterationMethodCode = "kana"

	// TransliterationKorean is the Revised Romanization of Korean.
	TransliterationKorean TransliterationMethodCode = "kore"

	// TransliterationThai is Thai, ISO 11940-2:2007.
	TransliterationThai TransliterationMethodCode = "thai"

	// TransliterationOther is a script not listed above.
	TransliterationOther TransliterationMethodCode = "othr"
)

// transliterationMethodCodes is every value accepted when decoding.
var transliterationMethodCodes = []TransliterationMethodCode{
	TransliterationArabic,
	TransliterationPersian,
	TransliterationArmenian,
	TransliterationCyrillic,
	TransliterationDevanagari,
	TransliterationGeorgian,
	TransliterationGreek,
	TransliterationHan,
	TransliterationHebrew,
	TransliterationKana,
	TransliterationKorean,
	TransliterationThai,
	TransliterationOther,
}

// UnmarshalText decodes a code, returning [ErrUnknownCode] if it is not valid.
func (c *TransliterationMethodCode) UnmarshalText(text []byte) error {
	return unmarshalCode(c, text, transliterationMethodCodes)
}

//===========================================================================
// Payload Version
//===========================================================================

// PayloadVersionCode is the version of IVMS 101 that a payload complies with.
type PayloadVersionCode string

const (
	// PayloadVersion101 is IVMS 101, published May 2020.
	PayloadVersion101 PayloadVersionCode = "101"

	// PayloadVersion101_2023 is IVMS 101.2023, published August 2023.
	PayloadVersion101_2023 PayloadVersionCode = "101.2023"
)

// payloadVersionCodes is every value accepted when decoding.
var payloadVersionCodes = []PayloadVersionCode{
	PayloadVersion101,
	PayloadVersion101_2023,
}

// UnmarshalText decodes a code, returning [ErrUnknownCode] if it is not valid.
func (c *PayloadVersionCode) UnmarshalText(text []byte) error {
	return unmarshalCode(c, text, payloadVersionCodes)
}

//===========================================================================
// Helpers
//===========================================================================

// unmarshalCode stores text in dst if it is one of the codes, and otherwise
// leaves dst unchanged and returns an error naming the type and the value.
func unmarshalCode[T ~string](dst *T, text []byte, codes []T) error {
	code := T(text)
	if !slices.Contains(codes, code) {
		return fmt.Errorf("%w: %q is not a %T", ErrUnknownCode, code, code)
	}

	*dst = code
	return nil
}
