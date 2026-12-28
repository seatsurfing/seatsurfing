import { Entity } from "./Entity";
import Ajax from "../util/Ajax";
import Organization from "./Organization";
import { BuddyBooking } from "./Buddy";
import { PermissionMap } from "./Permission";

export default class User extends Entity {
  // How the account authenticates. Access is granted by assigned roles.
  static AccountTypePerson: number = 0;
  static AccountTypeServiceAccountRO: number = 1;
  static AccountTypeServiceAccountRW: number = 2;

  static AuthMethodPassword: string = "password";
  static AuthMethodProvider: string = "provider";
  static AuthMethodInvitation: string = "invitation";

  id: string;
  email: string;
  firstname: string;
  lastname: string;
  organizationId: string;
  organization: Organization;
  authProviderId: string;
  requirePassword: boolean;
  passwordPending: boolean;
  /** Whether the account is disabled for good. Read from the server. */
  disabled: boolean;
  /**
   * Set this to disable or re-enable the account on the next save. Null keeps
   * the current state.
   */
  changeDisabled: boolean | null;
  /** Set while the account is locked temporarily after failed logins. */
  banExpiry: Date | null;
  accountType: number;
  /** IDs of the roles assigned to this user. */
  roleIds: string[];
  systemRoleNames: string[];
  password: string;
  sendInvitation: boolean;
  firstBooking: BuddyBooking | null;
  totpEnabled: boolean;
  hasPasskeys: boolean;
  lastActivity: Date | null;
  /** Null for users created before the creation date was recorded. */
  createdAt: Date | null;
  /**
   * Whether the requesting user may modify this account. Only reported when
   * loading a single user; false if the account holds access beyond the
   * requester's own.
   */
  canManage: boolean;

  constructor() {
    super();
    this.id = "";
    this.email = "";
    this.firstname = "";
    this.lastname = "";
    this.organizationId = "";
    this.organization = new Organization();
    this.authProviderId = "";
    this.requirePassword = false;
    this.passwordPending = false;
    this.disabled = false;
    this.changeDisabled = null;
    this.banExpiry = null;
    this.accountType = User.AccountTypePerson;
    this.roleIds = [];
    this.systemRoleNames = [];
    this.password = "";
    this.sendInvitation = false;
    this.firstBooking = null;
    this.totpEnabled = false;
    this.hasPasskeys = false;
    this.lastActivity = null;
    this.createdAt = null;
    this.canManage = true;
  }

  serialize(): Object {
    return Object.assign(super.serialize(), {
      email: this.email,
      firstname: this.firstname,
      lastname: this.lastname,
      accountType: this.accountType,
      password: this.password,
      sendInvitation: this.sendInvitation,
      authProviderId: this.authProviderId,
      organizationId: this.organizationId,
      ...(this.changeDisabled !== null && { disabled: this.changeDisabled }),
    });
  }

  deserialize(input: any): void {
    super.deserialize(input);
    this.email = input.email;
    this.firstname = input.firstname;
    this.lastname = input.lastname;
    this.organizationId = input.organizationId;
    if (input.organization) {
      this.organization.deserialize(input.organization);
    }
    if (input.authProviderId) {
      this.authProviderId = input.authProviderId;
    }
    if (input.requirePassword) {
      this.requirePassword = input.requirePassword;
    }
    if (input.passwordPending !== undefined) {
      this.passwordPending = input.passwordPending;
    }
    this.disabled = input.disabled ?? false;
    this.banExpiry = input.banExpiry ? new Date(input.banExpiry) : null;
    this.accountType = input.accountType ?? User.AccountTypePerson;
    this.roleIds = input.roleIds ?? [];
    this.systemRoleNames = input.systemRoleNames ?? [];
    this.totpEnabled = input.totpEnabled;
    this.hasPasskeys = input.hasPasskeys ?? false;
    this.lastActivity = input.lastActivity
      ? new Date(input.lastActivity)
      : null;
    this.createdAt = input.createdAt ? new Date(input.createdAt) : null;
    this.canManage = input.canManage ?? true;
  }

  getBackendUrl(): string {
    return "/user/";
  }

  async save(): Promise<User> {
    await Ajax.saveEntity(this, this.getBackendUrl());
    return this;
  }

  async delete(): Promise<void> {
    await Ajax.delete(this.getBackendUrl() + Ajax.path`${this.id}`);
  }

  static async changeOwnPassword(
    currentPassword: string,
    password: string,
  ): Promise<void> {
    await Ajax.putData(
      "/user/me/password",
      { currentPassword, password },
      (status) => status === 400,
    );
  }

  static async getCount(): Promise<number> {
    const result = await Ajax.get("/user/count");
    return result.json.count;
  }

  static async getSelf(): Promise<UserSelf> {
    const result = await Ajax.get("/user/me");
    const e: UserSelf = new UserSelf();
    e.deserialize(result.json);
    return e;
  }

  static async get(id: string): Promise<User> {
    const result = await Ajax.get(Ajax.path`/user/${id}`);
    const e: User = new User();
    e.deserialize(result.json);
    return e;
  }

  static async list(params?: { search: string | null }): Promise<User[]> {
    const result = await Ajax.get(
      "/user/" +
        (params && params.search
          ? "?q=" + encodeURIComponent(params.search)
          : ""),
    );
    const list: User[] = [];
    (result.json as []).forEach((item) => {
      const e: User = new User();
      e.deserialize(item);
      list.push(e);
    });
    return list;
  }

  static async generateTotp(): Promise<TotpGenerateResponse> {
    const result = await Ajax.get("/user/totp/generate");
    const e: TotpGenerateResponse = new TotpGenerateResponse();
    e.qrCode = result.json.image;
    e.stateId = result.json.stateId;
    return e;
  }

  static async validateTotp(stateId: string, code: string): Promise<void> {
    const payload = {
      code: code,
      stateId: stateId,
    };
    await Ajax.postData(
      "/user/totp/validate",
      payload,
      (status) => status === 400, // mark code as invalid instead of showing the global error modal
    );
  }

  static async getTotpSecret(stateId: string): Promise<string> {
    const result = await Ajax.get(Ajax.path`/user/totp/${stateId}/secret`);
    return result.json.secret;
  }

  static async disableTotp(): Promise<void> {
    await Ajax.postData("/user/totp/disable", null);
  }

  static async adminUnlock(userId: string): Promise<void> {
    await Ajax.delete(Ajax.path`/user/${userId}/lock`);
  }

  static async adminResetPasskeys(userId: string): Promise<void> {
    await Ajax.delete(Ajax.path`/user/${userId}/passkeys`);
  }

  static async adminResetTotp(userId: string): Promise<void> {
    await Ajax.delete(Ajax.path`/user/${userId}/totp`);
  }

  static async getApiTokenStatus(userId: string): Promise<boolean> {
    const result = await Ajax.get(Ajax.path`/user/${userId}/api-token`);
    return result.json.configured as boolean;
  }

  static async generateApiToken(userId: string): Promise<string> {
    const result = await Ajax.postData(
      Ajax.path`/user/${userId}/api-token`,
      null,
    );
    return result.json.token as string;
  }

  static async revokeApiToken(userId: string): Promise<void> {
    await Ajax.delete(Ajax.path`/user/${userId}/api-token`);
  }
}

export class UserSelf extends User {
  isPrimaryDomain: boolean;
  /** The signed-in user's resolved access, keyed by permission name. */
  permissions: PermissionMap;

  constructor() {
    super();
    this.isPrimaryDomain = false;
    this.permissions = {};
  }

  deserialize(input: any): void {
    super.deserialize(input);
    this.isPrimaryDomain = input.isPrimaryDomain ?? false;
    this.permissions = input.permissions ?? {};
  }
}

export class TotpGenerateResponse {
  qrCode: string;
  stateId: string;

  constructor() {
    this.qrCode = "";
    this.stateId = "";
  }
}
