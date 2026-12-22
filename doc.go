// Package ivms implements the InterVASP Messaging Standard (IVMS) 101.2023
// data model, which VASPs use to exchange originator and beneficiary
// information for travel rule transactions.
//
// The package is being built up in stages: the protocol buffers, native Go
// structs, serialization, and reference data each arrive in their own change.
// The IVMS 101.2023 JSON schema that the structs are checked against lives in
// the testdata directory.
package ivms
