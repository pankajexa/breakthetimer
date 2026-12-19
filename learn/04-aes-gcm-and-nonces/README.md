# 04 AES-GCM and nonces (60 min)

## Why this matters

The relay encrypts everything with AES-256-GCM, which is a strong, modern
cipher. You won't break AES. But AES-GCM depends on one rule, and when
software breaks that rule, the encryption fails even though the key stays
secret.

## Concepts

### 1. XOR

XOR (`^` in Go) compares two bits: 1 if they differ, 0 if they're the same.
Two properties do all the work in this module:

```
a ^ b ^ b == a        // XOR-ing with the same thing twice undoes it
a ^ a     == 0
```

### 2. Keystreams

A stream cipher turns a key and a **nonce** ("number used once") into a long
string of random-looking bytes called the **keystream**, then XORs it with
your message:

```
ciphertext = plaintext ^ keystream
plaintext  = ciphertext ^ keystream
```

Anyone without the key can't produce the keystream, so they can't read the
message.

### 3. AES-GCM

AES-GCM is a stream cipher built from AES (the "counter mode" part) plus an
**authentication tag**:

- `Seal(nonce, plaintext, additionalData)` returns the ciphertext with a
  16-byte tag on the end.
- `Open(...)` recomputes the tag and **refuses** anything that was changed,
  including the *additional data*, which is authenticated but not encrypted.
  The relay uses its frame header as additional data.
- With the wrong key, `Open` fails. That's a reliable yes/no test of whether a
  key is right.

### 4. The one rule

**Never use the same nonce twice with the same key.** The keystream depends
only on the key and the nonce, so the same pair gives the same keystream:

```
c1 = p1 ^ ks
c2 = p2 ^ ks
c1 ^ c2 = p1 ^ p2         // the keystream cancels out
```

If you know or can guess `p1`, then `p2 = c1 ^ c2 ^ p1`, and you never needed
the key. (Reusing a nonce also lets an attacker forge tags, but reading
messages is enough for us.)

### 5. Known plaintext

Real systems send plenty of predictable messages: status pings, headers,
fixed greetings. If you can predict a message byte for byte, you know its
plaintext.

### 6. Where nonces come from

- **Random:** 96 random bits from `crypto/rand`. Fine.
- **A counter:** fine *only if it can never repeat* for the same key, ever,
  including after a crash or a restart.

## Ask your AI

- "Draw how AES-GCM encrypts one message: key, nonce, keystream, tag."
- "Why is reusing a nonce in AES-GCM called a 'two-time pad'?"
- "What exactly does the GCM tag protect?"

## Exercise

[`exercises/keystream.go`](exercises/keystream.go) has two TODOs. The test
encrypts two messages with the same key and nonce, gives you one plaintext,
and asks for the other. Read `TestTagCatchesTampering` too; it already passes
and shows what the tag is for.

```
go test ./learn/04-aes-gcm-and-nonces/...
```

## Checkpoint

You can explain, in two or three sentences:

- Why reusing a nonce breaks AES-GCM even though the key stays secret.
- Why a counter-based nonce can be safe or unsafe depending on what happens
  when the program restarts.
- How `Open` lets you check whether a key is right.
