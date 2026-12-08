<script lang="ts">
  import AdminProfilesEditor from "$lib/components/AdminProfilesEditor.svelte";
  import { globalStore } from "$lib/stores/global";
  import type { Writable } from "svelte/store";
  import type { AdminProfilesEditPageData } from "$lib/svelte-types";

  // The browser harness replaces the application store with a writable stub.
  // The editor reads the claims when it mounts, so they are set first.
  // ?as=hr (or admin,hr) signs in with those claims; admin by default.
  const params = new URLSearchParams(location.search);
  (globalStore as unknown as Writable<{ claims: string[] }>).set({
    claims: (params.get("as") ?? "admin").split(","),
  });

  // ?person=holder opens a project approver; otherwise a person who is no
  // kind of approver.
  const holder = params.get("person") === "holder";
  const data = {
    editing: true,
    id: holder ? "ap_holder" : "ap_new",
    item: {
      id: holder ? "ap_holder" : "ap_new",
      uid: holder ? "u_holder" : "u_new",
      active: true,
      work_week_hours: 40,
      default_charge_out_rate: 50,
      payroll_id: "7101",
      skip_min_time_check: "no",
      default_branch: "",
      job_title: "",
      mobile_phone: "",
      opening_date: "",
      opening_op: 0,
      opening_ov: 0,
      personal_vehicle_insurance_expiry: "",
      salary: false,
      off_rotation_permitted: false,
      untracked_time_off: false,
      time_sheet_expected: true,
      allow_personal_reimbursement: false,
      po_approver_props_id: "",
    },
  } as unknown as AdminProfilesEditPageData;
</script>

<AdminProfilesEditor {data} />
