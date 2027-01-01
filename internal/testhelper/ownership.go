// Package testhelper provides fixtures shared by workflow tests.
package testhelper

// OwnershipSubmission formats a Form 4 with an accession and optional holdings XML.
const OwnershipSubmission = `<SEC-DOCUMENT>%[1]s.txt
<SEC-HEADER>header
ACCESSION NUMBER: %[1]s
CONFORMED SUBMISSION TYPE: 4
CENTRAL INDEX KEY: 0000000100
FILED AS OF DATE: 20260215
CONFORMED PERIOD OF REPORT: 20260210
PUBLIC DOCUMENT COUNT: 1
</SEC-HEADER>
<DOCUMENT>
<TYPE>4
<SEQUENCE>1
<FILENAME>form4.xml
<TEXT>
<XML>
<ownershipDocument>
<documentType>4</documentType>
<periodOfReport>2026-02-10</periodOfReport>
<issuer><issuerCik>0000000100</issuerCik><issuerName>Example Inc</issuerName>
<issuerTradingSymbol>EXM</issuerTradingSymbol></issuer>
<reportingOwner><reportingOwnerId><rptOwnerCik>0000000200</rptOwnerCik>
<rptOwnerName>Owner One</rptOwnerName></reportingOwnerId>
<reportingOwnerRelationship><isDirector>1</isDirector></reportingOwnerRelationship>
</reportingOwner>
%[2]s</ownershipDocument>
</XML>
</TEXT>
</DOCUMENT>
</SEC-DOCUMENT>
`
