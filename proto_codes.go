package ivms

import (
	"fmt"

	"go.trisa.dev/ivms/pb"
)

// The mappings between the code lists and their protocol buffer enums. An enum
// value that is missing from a table has no IVMS 101.2023 code: the zero value
// of the legal person name type and address type enums, which is named MISC
// but is not on either list, and the unspecified payload version.

var naturalPersonNameTypeEnums = map[NaturalPersonNameTypeCode]pb.NaturalPersonNameTypeCode{
	NaturalPersonNameAlias:  pb.NaturalPersonNameTypeCode_NATURAL_PERSON_NAME_TYPE_CODE_ALIA,
	NaturalPersonNameBirth:  pb.NaturalPersonNameTypeCode_NATURAL_PERSON_NAME_TYPE_CODE_BIRT,
	NaturalPersonNameMaiden: pb.NaturalPersonNameTypeCode_NATURAL_PERSON_NAME_TYPE_CODE_MAID,
	NaturalPersonNameLegal:  pb.NaturalPersonNameTypeCode_NATURAL_PERSON_NAME_TYPE_CODE_LEGL,
	NaturalPersonNameMisc:   pb.NaturalPersonNameTypeCode_NATURAL_PERSON_NAME_TYPE_CODE_MISC,
}

var legalPersonNameTypeEnums = map[LegalPersonNameTypeCode]pb.LegalPersonNameTypeCode{
	LegalPersonNameLegal:   pb.LegalPersonNameTypeCode_LEGAL_PERSON_NAME_TYPE_CODE_LEGL,
	LegalPersonNameShort:   pb.LegalPersonNameTypeCode_LEGAL_PERSON_NAME_TYPE_CODE_SHRT,
	LegalPersonNameTrading: pb.LegalPersonNameTypeCode_LEGAL_PERSON_NAME_TYPE_CODE_TRAD,
}

var addressTypeEnums = map[AddressTypeCode]pb.AddressTypeCode{
	AddressTypeHome:       pb.AddressTypeCode_ADDRESS_TYPE_CODE_HOME,
	AddressTypeBusiness:   pb.AddressTypeCode_ADDRESS_TYPE_CODE_BIZZ,
	AddressTypeGeographic: pb.AddressTypeCode_ADDRESS_TYPE_CODE_GEOG,
}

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

var payloadVersionEnums = map[PayloadVersionCode]pb.PayloadVersionCode{
	PayloadVersion101:      pb.PayloadVersionCode_PAYLOAD_VERSION_CODE_101,
	PayloadVersion101_2023: pb.PayloadVersionCode_PAYLOAD_VERSION_CODE_101_2023,
}

// codeToProto looks a code up in its table, returning [ErrUnknownCode] if it is
// not there. An empty code is not there, so callers with an optional field must
// skip it.
func codeToProto[C ~string, E ~int32](code C, enums map[C]E) (E, error) {
	enum, ok := enums[code]
	if !ok {
		return 0, fmt.Errorf("%w: %q is not a %T", ErrUnknownCode, code, code)
	}
	return enum, nil
}

// codeFromProto finds the code of an enum value, returning [ErrUnknownCode] if
// no code maps to it.
func codeFromProto[C ~string, E ~int32](enum E, enums map[C]E) (C, error) {
	for code, value := range enums {
		if value == enum {
			return code, nil
		}
	}
	return "", fmt.Errorf("%w: %T value %v has no code", ErrUnknownCode, enum, enum)
}

// dateToProto writes a date as the protocol buffer string. The zero date is an
// empty string. It returns [ErrInvalidDate] if the year does not fit in four
// digits.
func dateToProto(date Date) (string, error) {
	text, err := date.MarshalText()
	if err != nil {
		return "", err
	}
	return string(text), nil
}

// dateFromProto reads the protocol buffer string of a date. An empty string is
// the zero date, and any other string is parsed as [Date.UnmarshalText] does.
func dateFromProto(text string) (date Date, err error) {
	if text == "" {
		return Date{}, nil
	}
	err = date.UnmarshalText([]byte(text))
	return date, err
}
