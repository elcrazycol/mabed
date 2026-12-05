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
  QueryClient as StargateQueryClient,
  SigningStargateClient,
  coin,
  createProtobufRpcClient,
  setupBankExtension,
  type BankExtension,
  type DeliverTxResponse,
  type IndexedTx,
  type StdFee,
} from "@cosmjs/stargate";

import { MsgCreateAccount } from "./gen/mabed/accounts/v1/accounts.ts";
import { MsgTransfer } from "./gen/mabed/payments/v1/payments.ts";
import {
  MsgBurn,
  MsgCreateDenom,
  MsgFreezeAccount,
  MsgMint,
} from "./gen/mabed/tokenfactory/v1/tokenfactory.ts";
import {
  MsgBurnNFT,
  MsgCreateClass,
  MsgMintNFT,
  MsgTransferNFT,
} from "./gen/mabed/nftfactory/v1/nftfactory.ts";
import {
  AppStatus,
  MsgCreateApp,
  MsgSetAppStatus,
  MsgUpdateApp,
  QueryClientImpl as AppsQueryClient,
} from "./gen/mabed/apps/v1/apps.ts";
import {
  MsgProposeFeeToken,
  MsgReviewFeeToken,
  QueryClientImpl as FeesQueryClient,
} from "./gen/mabed/fees/v1/fees.ts";
import { QueryClientImpl as TokenFactoryQueryClient } from "./gen/mabed/tokenfactory/v1/tokenfactory.ts";
import { QueryClientImpl as NftFactoryQueryClient } from "./gen/mabed/nftfactory/v1/nftfactory.ts";
import { connectComet } from "@cosmjs/tendermint-rpc";

export const DENOM = "umbd";
export const DEFAULT_RPC = "http://127.0.0.1:26657";

export const TYPE_URL = {
  createAccount: "/mabed.accounts.v1.MsgCreateAccount",
  transfer: "/mabed.payments.v1.MsgTransfer",
  createDenom: "/mabed.tokenfactory.v1.MsgCreateDenom",
  mint: "/mabed.tokenfactory.v1.MsgMint",
  burn: "/mabed.tokenfactory.v1.MsgBurn",
  freeze: "/mabed.tokenfactory.v1.MsgFreezeAccount",
  createClass: "/mabed.nftfactory.v1.MsgCreateClass",
  mintNft: "/mabed.nftfactory.v1.MsgMintNFT",
  burnNft: "/mabed.nftfactory.v1.MsgBurnNFT",
  transferNft: "/mabed.nftfactory.v1.MsgTransferNFT",
  createApp: "/mabed.apps.v1.MsgCreateApp",
  updateApp: "/mabed.apps.v1.MsgUpdateApp",
  setAppStatus: "/mabed.apps.v1.MsgSetAppStatus",
  proposeFeeToken: "/mabed.fees.v1.MsgProposeFeeToken",
  reviewFeeToken: "/mabed.fees.v1.MsgReviewFeeToken",
} as const;

/** Registers Mabed messages on a CosmJS registry. */
export function mabedRegistry(): Registry {
  const registry = new Registry();
  registry.register(
    TYPE_URL.createAccount,
    MsgCreateAccount as unknown as GeneratedType,
  );
  registry.register(TYPE_URL.transfer, MsgTransfer as unknown as GeneratedType);
  registry.register(TYPE_URL.createDenom, MsgCreateDenom as unknown as GeneratedType);
  registry.register(TYPE_URL.mint, MsgMint as unknown as GeneratedType);
  registry.register(TYPE_URL.burn, MsgBurn as unknown as GeneratedType);
  registry.register(TYPE_URL.freeze, MsgFreezeAccount as unknown as GeneratedType);
  registry.register(TYPE_URL.createClass, MsgCreateClass as unknown as GeneratedType);
  registry.register(TYPE_URL.mintNft, MsgMintNFT as unknown as GeneratedType);
  registry.register(TYPE_URL.burnNft, MsgBurnNFT as unknown as GeneratedType);
  registry.register(TYPE_URL.transferNft, MsgTransferNFT as unknown as GeneratedType);
  registry.register(TYPE_URL.createApp, MsgCreateApp as unknown as GeneratedType);
  registry.register(TYPE_URL.updateApp, MsgUpdateApp as unknown as GeneratedType);
  registry.register(TYPE_URL.setAppStatus, MsgSetAppStatus as unknown as GeneratedType);
  registry.register(TYPE_URL.proposeFeeToken, MsgProposeFeeToken as unknown as GeneratedType);
  registry.register(TYPE_URL.reviewFeeToken, MsgReviewFeeToken as unknown as GeneratedType);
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

// ---------------------------------------------------------------------------
// Token factory
// ---------------------------------------------------------------------------

/** Canonical denom of an app token. */
export function denomFor(address: string, subdenom: string): string {
  return `factory/${address}/${subdenom}`;
}

export interface CreateTokenOptions {
  subdenom: string;
  name: string;
  symbol: string;
  decimals?: number;
  description?: string;
  uri?: string;
  /** Defaults to the creator. */
  admin?: string;
  /** Links the token to an app namespace. */
  appId?: string;
  fee?: StdFee;
}

/**
 * Creates an app token. The transaction must carry a non-zero fee, which keeps
 * token creation from being free state bloat.
 */
export async function createToken(
  ctx: MabedContext,
  options: CreateTokenOptions,
): Promise<{ denom: string; response: DeliverTxResponse }> {
  const msg = {
    creator: fromBech32(ctx.address).data,
    subdenom: options.subdenom,
    name: options.name,
    symbol: options.symbol,
    decimals: options.decimals ?? 6,
    description: options.description ?? "",
    uri: options.uri ?? "",
    admin: fromBech32(options.admin ?? ctx.address).data,
    appId: options.appId ?? "",
  };
  const response = await ctx.client.signAndBroadcast(
    ctx.address,
    [{ typeUrl: TYPE_URL.createDenom, value: msg }],
    options.fee ?? defaultFee(),
  );
  return { denom: denomFor(ctx.address, options.subdenom), response };
}

export interface MintTokenOptions {
  denom: string;
  amount: string;
  recipient: string;
  fee?: StdFee;
}

/** Mints tokens. The wallet must be the token admin. */
export async function mintToken(
  ctx: MabedContext,
  options: MintTokenOptions,
): Promise<DeliverTxResponse> {
  const msg = {
    authority: fromBech32(ctx.address).data,
    denom: options.denom,
    amount: { denom: options.denom, amount: options.amount },
    recipient: fromBech32(options.recipient).data,
  };
  return ctx.client.signAndBroadcast(
    ctx.address,
    [{ typeUrl: TYPE_URL.mint, value: msg }],
    options.fee ?? defaultFee(),
  );
}

export interface BurnTokenOptions {
  denom: string;
  amount: string;
  from: string;
  fee?: StdFee;
}

/** Burns tokens held by an account. The wallet must be the token admin. */
export async function burnToken(
  ctx: MabedContext,
  options: BurnTokenOptions,
): Promise<DeliverTxResponse> {
  const msg = {
    authority: fromBech32(ctx.address).data,
    denom: options.denom,
    amount: { denom: options.denom, amount: options.amount },
    from: fromBech32(options.from).data,
  };
  return ctx.client.signAndBroadcast(
    ctx.address,
    [{ typeUrl: TYPE_URL.burn, value: msg }],
    options.fee ?? defaultFee(),
  );
}

export interface FreezeTokenOptions {
  denom: string;
  account: string;
  frozen: boolean;
  fee?: StdFee;
}

/** Freezes or unfreezes an account for a token. The wallet must be the admin. */
export async function freezeToken(
  ctx: MabedContext,
  options: FreezeTokenOptions,
): Promise<DeliverTxResponse> {
  const msg = {
    authority: fromBech32(ctx.address).data,
    denom: options.denom,
    account: fromBech32(options.account).data,
    frozen: options.frozen,
  };
  return ctx.client.signAndBroadcast(
    ctx.address,
    [{ typeUrl: TYPE_URL.freeze, value: msg }],
    options.fee ?? defaultFee(),
  );
}

// ---------------------------------------------------------------------------
// NFT factory
// ---------------------------------------------------------------------------

/** Canonical id of an NFT collection. */
export function classIdFor(address: string, subdenom: string): string {
  return `class/${address}/${subdenom}`;
}

export interface CreateNftCollectionOptions {
  subdenom: string;
  name: string;
  symbol: string;
  description?: string;
  uri?: string;
  uriHash?: string;
  /** Defaults to the creator. */
  admin?: string;
  /** Links the collection to an app namespace. */
  appId?: string;
  fee?: StdFee;
}

/** Creates an NFT collection. The transaction must carry a non-zero fee. */
export async function createNftCollection(
  ctx: MabedContext,
  options: CreateNftCollectionOptions,
): Promise<{ classId: string; response: DeliverTxResponse }> {
  const msg = {
    creator: fromBech32(ctx.address).data,
    subdenom: options.subdenom,
    name: options.name,
    symbol: options.symbol,
    description: options.description ?? "",
    uri: options.uri ?? "",
    uriHash: options.uriHash ?? "",
    admin: fromBech32(options.admin ?? ctx.address).data,
    appId: options.appId ?? "",
  };
  const response = await ctx.client.signAndBroadcast(
    ctx.address,
    [{ typeUrl: TYPE_URL.createClass, value: msg }],
    options.fee ?? defaultFee(),
  );
  return { classId: classIdFor(ctx.address, options.subdenom), response };
}

export interface MintNftOptions {
  classId: string;
  nftId: string;
  recipient: string;
  uri?: string;
  uriHash?: string;
  fee?: StdFee;
}

/** Mints an NFT. The wallet must be the collection admin. */
export async function mintNft(
  ctx: MabedContext,
  options: MintNftOptions,
): Promise<DeliverTxResponse> {
  const msg = {
    authority: fromBech32(ctx.address).data,
    classId: options.classId,
    nftId: options.nftId,
    uri: options.uri ?? "",
    uriHash: options.uriHash ?? "",
    recipient: fromBech32(options.recipient).data,
  };
  return ctx.client.signAndBroadcast(
    ctx.address,
    [{ typeUrl: TYPE_URL.mintNft, value: msg }],
    options.fee ?? defaultFee(),
  );
}

export interface TransferNftOptions {
  classId: string;
  nftId: string;
  recipient: string;
  fee?: StdFee;
}

/** Transfers an NFT. The wallet must be the current owner. */
export async function transferNft(
  ctx: MabedContext,
  options: TransferNftOptions,
): Promise<DeliverTxResponse> {
  const msg = {
    authority: fromBech32(ctx.address).data,
    classId: options.classId,
    nftId: options.nftId,
    recipient: fromBech32(options.recipient).data,
  };
  return ctx.client.signAndBroadcast(
    ctx.address,
    [{ typeUrl: TYPE_URL.transferNft, value: msg }],
    options.fee ?? defaultFee(),
  );
}

export interface BurnNftOptions {
  classId: string;
  nftId: string;
  fee?: StdFee;
}

/** Burns an NFT. The wallet must be the admin or the owner. */
export async function burnNft(
  ctx: MabedContext,
  options: BurnNftOptions,
): Promise<DeliverTxResponse> {
  const msg = {
    authority: fromBech32(ctx.address).data,
    classId: options.classId,
    nftId: options.nftId,
  };
  return ctx.client.signAndBroadcast(
    ctx.address,
    [{ typeUrl: TYPE_URL.burnNft, value: msg }],
    options.fee ?? defaultFee(),
  );
}

// ---------------------------------------------------------------------------
// App namespaces
// ---------------------------------------------------------------------------

/** Canonical id of an app namespace. */
export function appIdFor(address: string, slug: string): string {
  return `app/${address}/${slug}`;
}

export interface CreateAppOptions {
  slug: string;
  name: string;
  description?: string;
  uri?: string;
  fee?: StdFee;
}

/** Creates an app namespace. The transaction must carry a non-zero fee. */
export async function createApp(
  ctx: MabedContext,
  options: CreateAppOptions,
): Promise<{ appId: string; response: DeliverTxResponse }> {
  const msg = {
    owner: fromBech32(ctx.address).data,
    slug: options.slug,
    name: options.name,
    description: options.description ?? "",
    uri: options.uri ?? "",
  };
  const response = await ctx.client.signAndBroadcast(
    ctx.address,
    [{ typeUrl: TYPE_URL.createApp, value: msg }],
    options.fee ?? defaultFee(),
  );
  return { appId: appIdFor(ctx.address, options.slug), response };
}

export interface UpdateAppOptions {
  appId: string;
  name: string;
  description?: string;
  uri?: string;
  fee?: StdFee;
}

export async function updateApp(
  ctx: MabedContext,
  options: UpdateAppOptions,
): Promise<DeliverTxResponse> {
  const msg = {
    owner: fromBech32(ctx.address).data,
    appId: options.appId,
    name: options.name,
    description: options.description ?? "",
    uri: options.uri ?? "",
  };
  return ctx.client.signAndBroadcast(
    ctx.address,
    [{ typeUrl: TYPE_URL.updateApp, value: msg }],
    options.fee ?? defaultFee(),
  );
}

export interface SetAppStatusOptions {
  appId: string;
  status: "active" | "frozen";
  fee?: StdFee;
}

/** Freezes or unfreezes an app. The wallet must be the app operator. */
export async function setAppStatus(
  ctx: MabedContext,
  options: SetAppStatusOptions,
): Promise<DeliverTxResponse> {
  const msg = {
    authority: fromBech32(ctx.address).data,
    appId: options.appId,
    status:
      options.status === "active"
        ? AppStatus.APP_STATUS_ACTIVE
        : AppStatus.APP_STATUS_FROZEN,
  };
  return ctx.client.signAndBroadcast(
    ctx.address,
    [{ typeUrl: TYPE_URL.setAppStatus, value: msg }],
    options.fee ?? defaultFee(),
  );
}

// ---------------------------------------------------------------------------
// Queries
// ---------------------------------------------------------------------------

/** Typed read-only clients for the Mabed modules. */
export interface MabedQueries {
  apps: AppsQueryClient;
  tokenfactory: TokenFactoryQueryClient;
  nftfactory: NftFactoryQueryClient;
  fees: FeesQueryClient;
  /** Bank balances and total supply. */
  bank: BankExtension["bank"];
  disconnect(): void;
}

/**
 * Connects read-only clients. Queries are separate from the signing client
 * because they do not need a key.
 */
export async function connectMabedQueries(rpc = DEFAULT_RPC): Promise<MabedQueries> {
  const cometClient = await connectComet(rpc);
  const queryClient = StargateQueryClient.withExtensions(
    cometClient,
    setupBankExtension,
  );
  const rpcClient = createProtobufRpcClient(queryClient);
  return {
    apps: new AppsQueryClient(rpcClient),
    tokenfactory: new TokenFactoryQueryClient(rpcClient),
    nftfactory: new NftFactoryQueryClient(rpcClient),
    fees: new FeesQueryClient(rpcClient),
    bank: queryClient.bank,
    disconnect: () => cometClient.disconnect(),
  };
}

/** Converts a bech32 address to the bytes the protobuf messages expect. */
export function addressToBytes(address: string): Uint8Array {
  return fromBech32(address).data;
}

// Public types used by the dashboard and other clients.
export type { App as AppInfo, Params as AppParams } from "./gen/mabed/apps/v1/apps.ts";
export type { DenomInfo as TokenInfo } from "./gen/mabed/tokenfactory/v1/tokenfactory.ts";
export type { ClassInfo as NftCollectionInfo, NFTRecord as NftRecordInfo } from "./gen/mabed/nftfactory/v1/nftfactory.ts";

// ---------------------------------------------------------------------------
// Fee allowlist proposals
// ---------------------------------------------------------------------------

export interface ProposeFeeTokenOptions {
  denom: string;
  /** Price in umbd per whole token unit. */
  priceUmbd: string;
  fee?: StdFee;
}

/** Token admin asks the operator to accept the token for transaction fees. */
export async function proposeFeeToken(
  ctx: MabedContext,
  options: ProposeFeeTokenOptions,
): Promise<DeliverTxResponse> {
  const msg = {
    proposer: fromBech32(ctx.address).data,
    denom: options.denom,
    priceUmbd: options.priceUmbd,
  };
  return ctx.client.signAndBroadcast(
    ctx.address,
    [{ typeUrl: TYPE_URL.proposeFeeToken, value: msg }],
    options.fee ?? defaultFee(),
  );
}

export interface ReviewFeeTokenOptions {
  denom: string;
  approve: boolean;
  fee?: StdFee;
}

/** Operator approves or rejects a fee-token proposal. */
export async function reviewFeeToken(
  ctx: MabedContext,
  options: ReviewFeeTokenOptions,
): Promise<DeliverTxResponse> {
  const msg = {
    authority: fromBech32(ctx.address).data,
    denom: options.denom,
    approve: options.approve,
  };
  return ctx.client.signAndBroadcast(
    ctx.address,
    [{ typeUrl: TYPE_URL.reviewFeeToken, value: msg }],
    options.fee ?? defaultFee(),
  );
}

export type { FeeProposal as FeeProposalInfo, Params as FeesParams } from "./gen/mabed/fees/v1/fees.ts";
