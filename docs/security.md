# Security

QR codes contain readable data. Validate the values your application supplies, especially the
account details and reference you print on a payment QR code.

## Payment data

`SEPATransfer` checks the IBAN's electronic format and international checksum. It does not check
national account-number rules, look up the account holder or verify that the account accepts
transfers. Validate the account and any bank identifier in your application. Supply a BIC when the
payment requires one, for example when it involves a SEPA participant outside the EEA.

The payload builder enforces the structured reference's length and rejects control characters.
Validate its scheme-specific structure and checksum before building the payload. Payment details
are not encrypted or authenticated. Print the payee, account, and any amount or reference next
to the code so the payer can compare them with the values shown in their banking app.

See the [security policy](../SECURITY.md) for reporting instructions.
