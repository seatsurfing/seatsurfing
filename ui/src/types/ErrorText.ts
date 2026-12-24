import RuntimeConfig from "@/components/RuntimeConfig";
import { TranslationFunc } from "@/components/withTranslation";

export const enum ResponseCode {
  BookingSlotConflict = 1001,
  BookingLocationMaxConcurrent = 1002,
  BookingTooManyUpcomingBookings = 1003,
  BookingTooManyDaysInAdvance = 1004,
  BookingInvalidMaxBookingDuration = 1005,
  BookingMaxConcurrentForUser = 1006,
  BookingInvalidMinBookingDuration = 1007,
  BookingMaxHoursBeforeDelete = 1008,
  BookingInPast = 1011,
  BookingInvalidWeekday = 1013,
  BookingLocationBlocked = 1016,
  BookingSpaceBlocked = 1017,
  BookingRejectedByPlugin = 1018,

  PresenceReportDateRangeTooLong = 2001,

  UsernameExists = 3001,

  UserCannotChangeOwnRoles = 3002,

  GroupNameAlreadyExists = 4001,
  GroupLastApproverPublicBooking = 4002,

  PasswordUpdateRequired = 5001,

  AuthProviderNameExists = 6001,
  AuthProviderHasUsers = 6002,

  RoleWouldLeaveOrgWithoutAdmin = 7001,
  RoleEscalationNotAllowed = 7002,
  RoleIsSystemRole = 7003,
  RoleCannotRemoveOwnAccess = 7004,
  RoleNameAlreadyExists = 7005,

  SpaceImageTooLarge = 8001,
  SpaceImageInvalidFormat = 8002,
  SpaceAttributeLabelAlreadyExists = 8003,
}

export default class ErrorText {
  static getTextForAppCode(code: number, t: TranslationFunc): string {
    const { INFOS } = RuntimeConfig;

    const errorMap: Partial<Record<ResponseCode, () => string>> = {
      [ResponseCode.BookingSlotConflict]: () => t("errorSlotConflict"),
      [ResponseCode.BookingLocationMaxConcurrent]: () =>
        t("errorTooManyConcurrent"),
      [ResponseCode.BookingInvalidMaxBookingDuration]: () =>
        t("errorMaxBookingDuration", { num: INFOS.maxBookingDurationHours }),
      [ResponseCode.BookingInvalidMinBookingDuration]: () =>
        t("errorMinBookingDuration", { num: INFOS.minBookingDurationHours }),
      [ResponseCode.BookingTooManyDaysInAdvance]: () =>
        t("errorDaysAdvance", { num: INFOS.maxDaysInAdvance }),
      [ResponseCode.BookingTooManyUpcomingBookings]: () =>
        t("errorBookingLimit", { num: INFOS.maxBookingsPerUser }),
      [ResponseCode.BookingMaxConcurrentForUser]: () =>
        t("errorConcurrentBookingLimit", {
          num: INFOS.maxConcurrentBookingsPerUser,
        }),
      [ResponseCode.BookingMaxHoursBeforeDelete]: () =>
        t("errorDeleteBookingBeforeMaxCancel", {
          num: INFOS.maxHoursBeforeDelete,
        }),
      [ResponseCode.BookingInPast]: () => t("errorInPast"),
      [ResponseCode.BookingInvalidWeekday]: () => t("errorInvalidWeekday"),
      [ResponseCode.BookingLocationBlocked]: () => t("errorLocationBlocked"),
      [ResponseCode.BookingSpaceBlocked]: () => t("errorSpaceBlocked"),
      [ResponseCode.BookingRejectedByPlugin]: () =>
        t("errorBookingRejectedByPlugin"),
      [ResponseCode.PresenceReportDateRangeTooLong]: () =>
        t("errorDateRangeTooLong"),
      [ResponseCode.UsernameExists]: () => t("errorUsernameExists"),
      [ResponseCode.UserCannotChangeOwnRoles]: () =>
        t("errorUserCannotChangeOwnRoles"),
      [ResponseCode.GroupNameAlreadyExists]: () =>
        t("errorGroupNameAlreadyExists"),
      [ResponseCode.GroupLastApproverPublicBooking]: () =>
        t("errorGroupLastApproverPublicBooking"),
      [ResponseCode.AuthProviderNameExists]: () =>
        t("errorAuthProviderNameExists"),
      [ResponseCode.AuthProviderHasUsers]: () => t("errorAuthProviderHasUsers"),
      [ResponseCode.RoleWouldLeaveOrgWithoutAdmin]: () =>
        t("errorRoleWouldLeaveOrgWithoutAdmin"),
      [ResponseCode.RoleEscalationNotAllowed]: () =>
        t("errorRoleEscalationNotAllowed"),
      [ResponseCode.RoleIsSystemRole]: () => t("errorRoleIsSystemRole"),
      [ResponseCode.RoleCannotRemoveOwnAccess]: () =>
        t("errorRoleCannotRemoveOwnAccess"),
      [ResponseCode.RoleNameAlreadyExists]: () =>
        t("errorRoleNameAlreadyExists"),
      [ResponseCode.SpaceImageTooLarge]: () => t("imageTooLarge"),
      [ResponseCode.SpaceImageInvalidFormat]: () => t("imageInvalidFormat"),
      [ResponseCode.SpaceAttributeLabelAlreadyExists]: () =>
        t("errorAttributeNameAlreadyExists"),
    };

    return errorMap[code as ResponseCode]?.() ?? t("errorUnknown");
  }
}
