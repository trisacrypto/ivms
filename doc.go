// Package ivms implements the InterVASP Messaging Standard (IVMS) 101.2023
// data model, which VASPs use to exchange originator and beneficiary
// information for travel rule transactions.
//
// [IdentityPayload] is a whole message. The types encode to and decode from JSON
// with [encoding/json], using the field names of the IVMS 101.2023 JSON schema.
// Decoding rejects unknown codes, invalid dates, and a [Person] that is not
// exactly one kind, but it does not otherwise validate a message.
//
// The pb subpackage holds the protocol buffers for the same data model. The
// package is being built up in stages: conversion between the two, other
// serializations, and validation each arrive in their own change.
package ivms
