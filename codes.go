package ivms

import (
	"fmt"
	"slices"
	"strings"

	"go.trisa.dev/ivms/pb"
)

// The code lists of IVMS 101.2023. Each is a string type whose values are the
// codes used on the wire. Decoding rejects a value that is not on the list,
// including an empty string and a code with the wrong case. For input that is
// less exact, the Parse functions accept a code in any case, with or without the
// prefix of its protocol buffer name.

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

// naturalPersonNameTypeEnums maps each code to its protocol buffer value.
var naturalPersonNameTypeEnums = map[NaturalPersonNameTypeCode]pb.NaturalPersonNameTypeCode{
	NaturalPersonNameAlias:  pb.NaturalPersonNameTypeCode_NATURAL_PERSON_NAME_TYPE_CODE_ALIA,
	NaturalPersonNameBirth:  pb.NaturalPersonNameTypeCode_NATURAL_PERSON_NAME_TYPE_CODE_BIRT,
	NaturalPersonNameMaiden: pb.NaturalPersonNameTypeCode_NATURAL_PERSON_NAME_TYPE_CODE_MAID,
	NaturalPersonNameLegal:  pb.NaturalPersonNameTypeCode_NATURAL_PERSON_NAME_TYPE_CODE_LEGL,
	NaturalPersonNameMisc:   pb.NaturalPersonNameTypeCode_NATURAL_PERSON_NAME_TYPE_CODE_MISC,
}

// UnmarshalText decodes a code, returning [ErrUnknownCode] if it is not valid.
func (c *NaturalPersonNameTypeCode) UnmarshalText(text []byte) error {
	return unmarshalCode(c, text, naturalPersonNameTypeCodes)
}

// ParseNaturalPersonNameTypeCode returns the code that s names, ignoring case. s
// may be the code itself or its protocol buffer name. It returns
// [ErrUnknownCode] for any other value.
func ParseNaturalPersonNameTypeCode(s string) (NaturalPersonNameTypeCode, error) {
	return matchCode(s, "NATURAL_PERSON_NAME_TYPE_CODE_", naturalPersonNameTypeCodes)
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

// legalPersonNameTypeEnums maps each code to its protocol buffer value.
var legalPersonNameTypeEnums = map[LegalPersonNameTypeCode]pb.LegalPersonNameTypeCode{
	LegalPersonNameLegal:   pb.LegalPersonNameTypeCode_LEGAL_PERSON_NAME_TYPE_CODE_LEGL,
	LegalPersonNameShort:   pb.LegalPersonNameTypeCode_LEGAL_PERSON_NAME_TYPE_CODE_SHRT,
	LegalPersonNameTrading: pb.LegalPersonNameTypeCode_LEGAL_PERSON_NAME_TYPE_CODE_TRAD,
}

// UnmarshalText decodes a code, returning [ErrUnknownCode] if it is not valid.
func (c *LegalPersonNameTypeCode) UnmarshalText(text []byte) error {
	return unmarshalCode(c, text, legalPersonNameTypeCodes)
}

// ParseLegalPersonNameTypeCode returns the code that s names, ignoring case. s
// may be the code itself or its protocol buffer name. It returns
// [ErrUnknownCode] for any other value.
func ParseLegalPersonNameTypeCode(s string) (LegalPersonNameTypeCode, error) {
	return matchCode(s, "LEGAL_PERSON_NAME_TYPE_CODE_", legalPersonNameTypeCodes)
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

// addressTypeEnums maps each code to its protocol buffer value.
var addressTypeEnums = map[AddressTypeCode]pb.AddressTypeCode{
	AddressTypeHome:       pb.AddressTypeCode_ADDRESS_TYPE_CODE_HOME,
	AddressTypeBusiness:   pb.AddressTypeCode_ADDRESS_TYPE_CODE_BIZZ,
	AddressTypeGeographic: pb.AddressTypeCode_ADDRESS_TYPE_CODE_GEOG,
}

// UnmarshalText decodes a code, returning [ErrUnknownCode] if it is not valid.
func (c *AddressTypeCode) UnmarshalText(text []byte) error {
	return unmarshalCode(c, text, addressTypeCodes)
}

// ParseAddressTypeCode returns the code that s names, ignoring case. s
// may be the code itself or its protocol buffer name. It returns
// [ErrUnknownCode] for any other value.
func ParseAddressTypeCode(s string) (AddressTypeCode, error) {
	return matchCode(s, "ADDRESS_TYPE_CODE_", addressTypeCodes)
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

// nationalIdentifierTypeEnums maps each code to its protocol buffer value.
var nationalIdentifierTypeEnums = map[NationalIdentifierTypeCode]pb.NationalIdentifierTypeCode{
	NationalIdentifierAlienRegistration:     pb.NationalIdentifierTypeCode_NATIONAL_IDENTIFIER_TYPE_CODE_ARNU,
	NationalIdentifierPassport:              pb.NationalIdentifierTypeCode_NATIONAL_IDENTIFIER_TYPE_CODE_CCPT,
	NationalIdentifierRegistrationAuthority: pb.NationalIdentifierTypeCode_NATIONAL_IDENTIFIER_TYPE_CODE_RAID,
	NationalIdentifierDriverLicense:         pb.NationalIdentifierTypeCode_NATIONAL_IDENTIFIER_TYPE_CODE_DRLC,
	NationalIdentifierForeignInvestment:     pb.NationalIdentifierTypeCode_NATIONAL_IDENTIFIER_TYPE_CODE_FIIN,
	NationalIdentifierTax:                   pb.NationalIdentifierTypeCode_NATIONAL_IDENTIFIER_TYPE_CODE_TXID,
	NationalIdentifierSocialSecurity:        pb.NationalIdentifierTypeCode_NATIONAL_IDENTIFIER_TYPE_CODE_SOCS,
	NationalIdentifierIdentityCard:          pb.NationalIdentifierTypeCode_NATIONAL_IDENTIFIER_TYPE_CODE_IDCD,
	NationalIdentifierLEI:                   pb.NationalIdentifierTypeCode_NATIONAL_IDENTIFIER_TYPE_CODE_LEIX,
	NationalIdentifierMisc:                  pb.NationalIdentifierTypeCode_NATIONAL_IDENTIFIER_TYPE_CODE_MISC,
}

// UnmarshalText decodes a code, returning [ErrUnknownCode] if it is not valid.
func (c *NationalIdentifierTypeCode) UnmarshalText(text []byte) error {
	return unmarshalCode(c, text, nationalIdentifierTypeCodes)
}

// ParseNationalIdentifierTypeCode returns the code that s names, ignoring case. s
// may be the code itself or its protocol buffer name. It returns
// [ErrUnknownCode] for any other value.
func ParseNationalIdentifierTypeCode(s string) (NationalIdentifierTypeCode, error) {
	return matchCode(s, "NATIONAL_IDENTIFIER_TYPE_CODE_", nationalIdentifierTypeCodes)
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

// transliterationMethodEnums maps each code to its protocol buffer value.
var transliterationMethodEnums = map[TransliterationMethodCode]pb.TransliterationMethodCode{
	TransliterationArabic:     pb.TransliterationMethodCode_TRANSLITERATION_METHOD_CODE_ARAB,
	TransliterationPersian:    pb.TransliterationMethodCode_TRANSLITERATION_METHOD_CODE_ARAN,
	TransliterationArmenian:   pb.TransliterationMethodCode_TRANSLITERATION_METHOD_CODE_ARMN,
	TransliterationCyrillic:   pb.TransliterationMethodCode_TRANSLITERATION_METHOD_CODE_CYRL,
	TransliterationDevanagari: pb.TransliterationMethodCode_TRANSLITERATION_METHOD_CODE_DEVA,
	TransliterationGeorgian:   pb.TransliterationMethodCode_TRANSLITERATION_METHOD_CODE_GEOR,
	TransliterationGreek:      pb.TransliterationMethodCode_TRANSLITERATION_METHOD_CODE_GREK,
	TransliterationHan:        pb.TransliterationMethodCode_TRANSLITERATION_METHOD_CODE_HANI,
	TransliterationHebrew:     pb.TransliterationMethodCode_TRANSLITERATION_METHOD_CODE_HEBR,
	TransliterationKana:       pb.TransliterationMethodCode_TRANSLITERATION_METHOD_CODE_KANA,
	TransliterationKorean:     pb.TransliterationMethodCode_TRANSLITERATION_METHOD_CODE_KORE,
	TransliterationThai:       pb.TransliterationMethodCode_TRANSLITERATION_METHOD_CODE_THAI,
	TransliterationOther:      pb.TransliterationMethodCode_TRANSLITERATION_METHOD_CODE_OTHR,
}

// UnmarshalText decodes a code, returning [ErrUnknownCode] if it is not valid.
func (c *TransliterationMethodCode) UnmarshalText(text []byte) error {
	return unmarshalCode(c, text, transliterationMethodCodes)
}

// ParseTransliterationMethodCode returns the code that s names, ignoring case. s
// may be the code itself or its protocol buffer name. It returns
// [ErrUnknownCode] for any other value.
func ParseTransliterationMethodCode(s string) (TransliterationMethodCode, error) {
	return matchCode(s, "TRANSLITERATION_METHOD_CODE_", transliterationMethodCodes)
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

// payloadVersionEnums maps each code to its protocol buffer value.
var payloadVersionEnums = map[PayloadVersionCode]pb.PayloadVersionCode{
	PayloadVersion101:      pb.PayloadVersionCode_PAYLOAD_VERSION_CODE_101,
	PayloadVersion101_2023: pb.PayloadVersionCode_PAYLOAD_VERSION_CODE_101_2023,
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

// matchCode returns the code that text names, ignoring case and the prefix of
// its protocol buffer name.
func matchCode[T ~string](text, prefix string, codes []T) (T, error) {
	name := strings.TrimPrefix(strings.ToUpper(text), prefix)
	for _, code := range codes {
		if strings.EqualFold(name, string(code)) {
			return code, nil
		}
	}
	return "", fmt.Errorf("%w: %q is not a %T", ErrUnknownCode, text, T(""))
}
