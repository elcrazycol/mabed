/**
 * @mabed/sdk — a thin, typed client for the Mabed chain.
 *
 * It registers the custom message types on top of CosmJS, so a developer can
 * create a protocol account and send a payment with an order id from the same
 * `SigningStargateClient` they already use for Cosmos.
 */
import {
  Bip39,
  EnglishMnemonic,
  Secp256k1,
  Slip10,
  Slip10Curve,
  stringToPath,
} from "@cosmjs/crypto";
import { fromBech32 } from "@cosmjs/encoding";
import {
  DirectSecp256k1HdWallet,
  Registry,
  type GeneratedType,
} from "@cosmjs/proto-signing";
import {
  SigningStargateClient,
  coin,
  type DeliverTxResponse,
  type IndexedTx,
  type StdFee,
} from "@cosmjs/stargate";

import { MsgCreateAccount } from "./gen/mabed/accounts/v1/accounts.ts";
import { MsgTransfer } from "./gen/mabed/payments/v1/payments.ts";

export const DENOM = "umbd";
export const DEFAULT_RPC = "http://127.0.0.1:26657";

export const TYPE_URL = {
  createAccount: "/mabed.accounts.v1.MsgCreateAccount",
  transfer: "/mabed.payments.v1.MsgTransfer",
} as const;

/** Registers Mabed messages on a CosmJS registry. */
export function mabedRegistry(): Registry {
  const registry = new Registry();
  registry.register(
    TYPE_URL.createAccount,
    MsgCreateAccount as unknown as GeneratedType,
  );
  registry.register(TYPE_URL.transfer, MsgTransfer as unknown as GeneratedType);
  return registry;
}

export interface MabedContext {
  wallet: DirectSecp256k1HdWallet;
  client: SigningStargateClient;
  /** The account address derived from the wallet's key. */
  address: string;
  /** Kept to derive the compressed public key for account creation. */
  mnemonic: string;
}

export interface ConnectOptions {
  rpc?: string;
  mnemonic: string;
  prefix?: string;
}

/** Connects a signing client with Mabed message types registered. */
export async function connectMabed(options: ConnectOptions): Promise<MabedContext> {
  const wallet = await DirectSecp256k1HdWallet.fromMnemonic(options.mnemonic, {
    prefix: options.prefix ?? "mbd",
  });
  const [account] = await wallet.getAccounts();
  const client = await SigningStargateClient.connectWithSigner(
    options.rpc ?? DEFAULT_RPC,
    wallet,
    { registry: mabedRegistry() },
  );
  return { wallet, client, address: account.address, mnemonic: options.mnemonic };
}

/** Compressed secp256k1 public key for the standard Cosmos derivation path. */
export async function pubkeyFromMnemonic(mnemonic: string): Promise<Uint8Array> {
  const seed = await Bip39.mnemonicToSeed(new EnglishMnemonic(mnemonic));
  const { privkey } = Slip10.derivePath(
    Slip10Curve.Secp256k1,
    seed,
    stringToPath("m/44'/118'/0'/0/0"),
  );
  const { pubkey } = Secp256k1.makeKeypair(privkey);
  return Secp256k1.compressPubkey(pubkey);
}

/** Resolves a bech32 address from a mnemonic without connecting. */
export async function addressFromMnemonic(
  mnemonic: string,
  prefix = "mbd",
): Promise<string> {
  const wallet = await DirectSecp256k1HdWallet.fromMnemonic(mnemonic, { prefix });
  const [account] = await wallet.getAccounts();
  return account.address;
}

/** Default fee: a fixed, predictable 0.001 MBD worth of umbd. */
export function defaultFee(): StdFee {
  return { amount: [coin(1000, DENOM)], gas: "300000" };
}

/**
 * Creates the protocol account for the wallet's key.
 *
 * The account address is derived from the key, so the signer proves possession
 * before the chain writes any state. A non-zero fee is required (or a sponsor).
 */
export async function createAccount(
  ctx: MabedContext,
  fee: StdFee = defaultFee(),
): Promise<DeliverTxResponse> {
  const pubkey = await pubkeyFromMnemonic(ctx.mnemonic);
  const msg = {
    creator: fromBech32(ctx.address).data,
    initialPubkey: pubkey,
    guardians: { keys: [], threshold: 0, timelockSeconds: 0 },
  };
  return ctx.client.signAndBroadcast(
    ctx.address,
    [{ typeUrl: TYPE_URL.createAccount, value: msg }],
    fee,
  );
}

export interface TransferOptions {
  to: string;
  amount: string;
  denom?: string;
  memo?: string;
  /** Idempotency key: the same id can only be used once per sender. */
  orderId?: string;
  fee?: StdFee;
}

/**
 * Sends a payment. Unlike a bare bank send, the message carries a memo and an
 * order id, so a retried request cannot charge twice.
 */
export async function transfer(
  ctx: MabedContext,
  options: TransferOptions,
): Promise<DeliverTxResponse> {
  const msg = {
    sender: fromBech32(ctx.address).data,
    recipient: fromBech32(options.to).data,
    amount: [
      { denom: options.denom ?? DENOM, amount: options.amount },
    ],
    memo: options.memo ?? "",
    orderId: options.orderId ?? "",
  };
  return ctx.client.signAndBroadcast(
    ctx.address,
    [{ typeUrl: TYPE_URL.transfer, value: msg }],
    options.fee ?? defaultFee(),
  );
}

/** Waits until a transaction is indexed and returns it. */
export async function waitForTx(
  client: SigningStargateClient,
  hash: string,
  timeoutMs = 20_000,
): Promise<IndexedTx> {
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    const tx = await client.getTx(hash);
    if (tx) {
      return tx;
    }
    await new Promise((resolve) => setTimeout(resolve, 300));
  }
  throw new Error(`transaction ${hash} was not included within ${timeoutMs}ms`);
}

/** Formats a coin for human output. */
export function formatCoin(amount: string, denom = DENOM): string {
  return `${amount} ${denom}`;
}
