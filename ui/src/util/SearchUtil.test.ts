import { describe, it, expect, beforeEach } from "vitest";
import SearchUtil from "./SearchUtil";
import DateUtil from "./DateUtil";
import RuntimeConfig from "@/components/RuntimeConfig";
import { PermissionLevel } from "@/types/Permission";

describe("SearchUtil", () => {
  describe("getBookingLinkQuery", () => {
    it("links to the booked time and highlights the space", () => {
      expect(
        SearchUtil.getBookingLinkQuery(
          "loc",
          "space",
          new Date("2100-06-20T09:00:00Z"),
          new Date("2100-06-20T17:00:00Z"),
        ),
      ).toEqual({
        lid: "loc",
        enter: "2100-06-20T09:00",
        leave: "2100-06-20T17:00",
        hl: "space",
      });
    });

    it("starts now for a running multi-day booking without a space", () => {
      expect(
        SearchUtil.getBookingLinkQuery(
          "loc",
          "",
          new Date("2020-06-20T09:00:00Z"),
          new Date("2100-06-21T17:00:00Z"),
        ),
      ).toEqual({
        lid: "loc",
        enter: "now",
        leave: "2100-06-21T17:00",
        multiDay: "1",
      });
    });
  });

  describe("getSearchHints", () => {
    const t = (key: string) => key;
    const locationId = "location-1";
    const enter = new Date(); // future, within advance/duration limits
    enter.setDate(enter.getDate() + 5);
    enter.setHours(9, 0, 0, 0);
    const leave = new Date(enter);
    leave.setHours(12, 0, 0, 0); // 3h duration

    beforeEach(() => {
      RuntimeConfig.resetInfos();
      RuntimeConfig.INFOS.maxBookingsPerUser = 5;
      RuntimeConfig.INFOS.maxDaysInAdvance = 365;
      RuntimeConfig.INFOS.maxBookingDurationHours = 8;
      RuntimeConfig.INFOS.minBookingDurationHours = 1;
      RuntimeConfig.INFOS.permissions = {};
    });

    it("should return no hints for a valid selection", () => {
      const result = SearchUtil.getSearchHints(enter, leave, t, 0, locationId);
      expect(result).toEqual([]);
    });

    it("should still enforce the booking limit for a plain booking administrator without noAdminRestrictions", () => {
      RuntimeConfig.INFOS.permissions = { bookings: PermissionLevel.Admin };
      RuntimeConfig.INFOS.noAdminRestrictions = false;
      RuntimeConfig.INFOS.maxBookingsPerUser = 1;

      const result = SearchUtil.getSearchHints(enter, leave, t, 1, locationId);
      expect(result).toEqual(["errorBookingLimit"]);
    });

    it("should still enforce the booking limit when noAdminRestrictions is on but the user is not a booking administrator", () => {
      // bugfix regression: the previous check compared noAdminRestrictions against
      // the User.UserRoleSpaceAdmin constant (always truthy) instead of the actual
      // user's role, so restrictions were bypassed for every user.
      RuntimeConfig.INFOS.permissions = {};
      RuntimeConfig.INFOS.noAdminRestrictions = true;
      RuntimeConfig.INFOS.maxBookingsPerUser = 1;

      const result = SearchUtil.getSearchHints(enter, leave, t, 1, locationId);
      expect(result).toEqual(["errorBookingLimit"]);
    });

    it("should bypass the booking limit for a booking administrator when noAdminRestrictions is on", () => {
      RuntimeConfig.INFOS.permissions = { bookings: PermissionLevel.Admin };
      RuntimeConfig.INFOS.noAdminRestrictions = true;
      RuntimeConfig.INFOS.maxBookingsPerUser = 1;

      const result = SearchUtil.getSearchHints(enter, leave, t, 1, locationId);
      expect(result).toEqual([]);
    });

    it("should bypass the max booking duration restriction for a booking administrator when noAdminRestrictions is on", () => {
      RuntimeConfig.INFOS.permissions = { bookings: PermissionLevel.Admin };
      RuntimeConfig.INFOS.noAdminRestrictions = true;
      RuntimeConfig.INFOS.maxBookingDurationHours = 1; // selection is 3h, would normally fail

      const result = SearchUtil.getSearchHints(enter, leave, t, 0, locationId);
      expect(result).toEqual([]);
    });

    it("should still return errorPickArea for a booking administrator with noAdminRestrictions when no area is selected", () => {
      RuntimeConfig.INFOS.permissions = { bookings: PermissionLevel.Admin };
      RuntimeConfig.INFOS.noAdminRestrictions = true;

      const result = SearchUtil.getSearchHints(enter, leave, t, 0, "");
      expect(result).toEqual(["errorPickArea"]);
    });

    it("should return all applicable hints at once instead of only the first match", () => {
      RuntimeConfig.INFOS.maxBookingsPerUser = 1;
      RuntimeConfig.INFOS.maxBookingDurationHours = 1; // selection is 3h -> also fails

      const result = SearchUtil.getSearchHints(enter, leave, t, 1, "");
      expect(result).toEqual([
        "errorPickArea",
        "errorBookingLimit",
        "errorMaxBookingDuration",
      ]);
    });
  });

  describe("calculateNewEnterAndLeave", () => {
    const currentEnter = new Date(2026, 6, 15, 9, 0, 0, 0);
    const currentLeave = new Date(2026, 6, 15, 17, 0, 0, 0);

    it("should return null if enter and leave are both null", () => {
      const result = SearchUtil.calculateNewEnterAndLeave(
        currentEnter,
        currentLeave,
        false,
        false,
        false,
        "00:00",
        null,
        null,
      );
      expect(result).toBeNull();
    });

    it("should return null if enter and leave are unchanged", () => {
      const result = SearchUtil.calculateNewEnterAndLeave(
        currentEnter,
        currentLeave,
        false,
        false,
        false,
        "00:00",
        new Date(currentEnter),
        new Date(currentLeave),
      );
      expect(result).toBeNull();
    });

    it("should return null if only enter is given and unchanged", () => {
      const result = SearchUtil.calculateNewEnterAndLeave(
        currentEnter,
        currentLeave,
        false,
        false,
        false,
        "00:00",
        new Date(currentEnter),
        null,
      );
      expect(result).toBeNull();
    });

    it("should return null if only leave is given and unchanged", () => {
      const result = SearchUtil.calculateNewEnterAndLeave(
        currentEnter,
        currentLeave,
        false,
        false,
        false,
        "00:00",
        null,
        new Date(currentLeave),
      );
      expect(result).toBeNull();
    });

    it("should adopt both enter and leave as given when both change", () => {
      const enter = new Date(2026, 6, 16, 9, 0, 0, 0);
      const leave = new Date(2026, 6, 16, 17, 0, 0, 0);
      const result = SearchUtil.calculateNewEnterAndLeave(
        currentEnter,
        currentLeave,
        false,
        false,
        false,
        "00:00",
        enter,
        leave,
      );
      expect(result?.newEnter).toEqual(enter);
      expect(result?.newLeave).toEqual(leave);
    });

    it("should shift leave by the enter/leave diff when only enter changes and leave stays on the same day", () => {
      // diff is 8h, moving enter by one day keeps leave on the same (new) day
      const enter = new Date(2026, 6, 16, 9, 0, 0, 0);
      const result = SearchUtil.calculateNewEnterAndLeave(
        currentEnter,
        currentLeave,
        false,
        false,
        false,
        "00:00",
        enter,
        null,
      );
      expect(result?.newLeave).toEqual(new Date(2026, 6, 16, 17, 0, 0, 0));
    });

    it("bugfix: should clamp leave to end of enter's day if the diff-based leave would roll over to the next day and multi-day selection is disabled", () => {
      // enter stays on 2026-07-15 but moves close to midnight so that
      // adding the current enter/leave diff (1h) rolls the naive leave into 2026-07-16
      const shortEnter = new Date(2026, 6, 15, 9, 0, 0, 0);
      const shortLeave = new Date(2026, 6, 15, 10, 0, 0, 0); // diff = 1h
      const enter = new Date(2026, 6, 15, 23, 30, 0, 0);

      const result = SearchUtil.calculateNewEnterAndLeave(
        shortEnter,
        shortLeave,
        false, // selectionMultiDay
        false,
        false,
        "00:00",
        enter,
        null,
      );

      expect(result?.newEnter).toEqual(enter);
      expect(result?.newLeave).toEqual(DateUtil.setHoursToMax(enter));
      expect(DateUtil.isSameDay(result!.newLeave!, enter)).toBe(true);
    });

    it("should NOT clamp leave when it rolls over to the next day and multi-day selection is enabled", () => {
      const shortEnter = new Date(2026, 6, 15, 9, 0, 0, 0);
      const shortLeave = new Date(2026, 6, 15, 10, 0, 0, 0); // diff = 1h
      const enter = new Date(2026, 6, 15, 23, 30, 0, 0);

      const result = SearchUtil.calculateNewEnterAndLeave(
        shortEnter,
        shortLeave,
        true, // selectionMultiDay
        false,
        false,
        "00:00",
        enter,
        null,
      );

      expect(result?.newLeave).toEqual(new Date(2026, 6, 16, 0, 30, 0, 0));
    });

    it("should adopt leave as given when only leave changes", () => {
      const leave = new Date(2026, 6, 15, 18, 0, 0, 0);
      const result = SearchUtil.calculateNewEnterAndLeave(
        currentEnter,
        currentLeave,
        false,
        false,
        false,
        "00:00",
        null,
        leave,
      );
      expect(result?.newEnter).toBeUndefined();
      expect(result?.newLeave).toEqual(leave);
    });

    it("should clamp enter/leave to day min/max when dailyBasisBooking is active", () => {
      const enter = new Date(2026, 6, 16, 9, 0, 0, 0);
      const leave = new Date(2026, 6, 16, 17, 0, 0, 0);
      const result = SearchUtil.calculateNewEnterAndLeave(
        currentEnter,
        currentLeave,
        false,
        true, // dailyBasisBooking
        false,
        "00:00",
        enter,
        leave,
      );
      expect(result?.newEnter).toEqual(DateUtil.setHoursToMin(enter));
      expect(result?.newLeave).toEqual(DateUtil.setHoursToMax(leave));
    });

    it("should set enter to preferred workday start when the date changes with unchanged time and the new date is in the future", () => {
      const enter = new Date();
      enter.setDate(enter.getDate() + 5);
      enter.setHours(9, 0, 0, 0);
      const result = SearchUtil.calculateNewEnterAndLeave(
        currentEnter,
        currentLeave,
        false,
        false,
        true, // autoUpdateEnterTimeToPrefWorkdayStart
        "08:15",
        enter,
        null,
      );
      expect(result?.newEnter).toEqual(
        DateUtil.setTimeFromTimeString(enter, "08:15"),
      );
      expect(result?.autoUpdateEnterTimeToPrefWorkdayStart).toBe(true);
    });

    it("should turn off autoUpdateEnterTimeToPrefWorkdayStart once the user changes the time themselves", () => {
      const enter = new Date(2026, 6, 15, 11, 0, 0, 0); // same day, different time
      const result = SearchUtil.calculateNewEnterAndLeave(
        currentEnter,
        currentLeave,
        false,
        false,
        true, // autoUpdateEnterTimeToPrefWorkdayStart
        "08:15",
        enter,
        null,
      );
      expect(result?.autoUpdateEnterTimeToPrefWorkdayStart).toBe(false);
    });
  });
});
