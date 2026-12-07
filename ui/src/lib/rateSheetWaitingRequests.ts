// The project requests that stop a rate sheet's deactivation, as the
// rate_sheet_requests_waiting error of POST /api/rate_sheets/{id}/deactivate
// returns them: requests that use the sheet and wait for approval or job
// creation.

export interface RateSheetWaitingRequest {
  id: string;
  description: string;
  status: string;
}

// Returns the waiting requests from a pb.send error when the deactivation was
// refused because of them, or null for any other error.
export function rateSheetWaitingRequests(error: unknown): RateSheetWaitingRequest[] | null {
  const fieldError = (
    error as { data?: { data?: Record<string, { code?: string; data?: unknown }> } }
  )?.data?.data?.active;
  if (fieldError?.code !== "rate_sheet_requests_waiting") return null;
  const requests = (fieldError.data as { requests?: RateSheetWaitingRequest[] } | undefined)
    ?.requests;
  return Array.isArray(requests) ? requests : [];
}
