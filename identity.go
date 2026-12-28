package ivms

// IdentityPayload is an IVMS 101 message: the identity information that VASPs
// exchange about a travel rule transaction.
type IdentityPayload struct {
	// The originator of the transfer.
	Originator Originator `json:"originator" msgpack:"originator"`

	// The beneficiary of the transfer.
	Beneficiary Beneficiary `json:"beneficiary" msgpack:"beneficiary"`

	// The VASP that initiates the transfer.
	OriginatingVASP *OriginatingVASP `json:"originatingVASP,omitempty" msgpack:"originatingVASP,omitempty"`

	// The VASP that receives the transfer.
	BeneficiaryVASP *BeneficiaryVASP `json:"beneficiaryVASP,omitempty" msgpack:"beneficiaryVASP,omitempty"`

	// The intermediary VASPs that pass the transfer along.
	TransferPath *TransferPath `json:"transferPath,omitempty" msgpack:"transferPath,omitempty"`

	// Data describing the contents of the payload.
	PayloadMetadata PayloadMetadata `json:"payloadMetadata" msgpack:"payloadMetadata"`
}

// Originator is the account holder who allows a transfer from an account or,
// where there is no account, the person that places the order with the
// originating VASP.
type Originator struct {
	// The persons who are the originator.
	OriginatorPersons []Person `json:"originatorPerson" msgpack:"originatorPerson,allownil"`
}

// Beneficiary is the person or legal arrangement identified by the originator as
// the receiver of a transfer.
type Beneficiary struct {
	// The persons who are the beneficiary.
	BeneficiaryPersons []Person `json:"beneficiaryPerson" msgpack:"beneficiaryPerson,allownil"`
}

// OriginatingVASP wraps the VASP that initiates a transfer on behalf of the
// originator.
type OriginatingVASP struct {
	// The originating VASP.
	OriginatingVASP Person `json:"originatingVASP" msgpack:"originatingVASP"`
}

// BeneficiaryVASP wraps the VASP that receives a transfer, directly or through
// an intermediary, and makes the funds available to the beneficiary.
type BeneficiaryVASP struct {
	// The beneficiary VASP.
	BeneficiaryVASP Person `json:"beneficiaryVASP" msgpack:"beneficiaryVASP"`
}

// IntermediaryVASP is a VASP in a serial chain that receives and retransmits a
// transfer, and its place in that chain.
type IntermediaryVASP struct {
	// The intermediary VASP.
	IntermediaryVASP Person `json:"intermediaryVASP" msgpack:"intermediaryVASP"`

	// The position of the VASP in the chain, starting from zero.
	Sequence int64 `json:"sequence" msgpack:"sequence"`
}

// TransferPath is the chain of intermediary VASPs between the originating VASP
// and the beneficiary VASP.
type TransferPath struct {
	// The intermediary VASPs and their positions.
	TransferPath []IntermediaryVASP `json:"transferPath,omitempty" msgpack:"transferPath,omitempty"`
}

// PayloadMetadata describes the contents of a payload.
type PayloadMetadata struct {
	// The method used to write text from a national system of writing in Latin
	// script.
	TransliterationMethod TransliterationMethodCode `json:"transliterationMethod,omitempty" msgpack:"transliterationMethod,omitempty"`

	// The version of IVMS 101 that the payload complies with.
	PayloadVersion PayloadVersionCode `json:"payloadVersion" msgpack:"payloadVersion"`
}
