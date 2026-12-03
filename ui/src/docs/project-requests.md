# Project requests

Every new project and subjob starts as a request. An approver checks it, then procurement creates the job. A request can [find a sheet by rates](/docs/proposed-rates#find-a-sheet-by-rates) or [propose new rates](/docs/proposed-rates). To change a job's value later, see [Project value](/docs/project-value).

```flow
You | Create the request | Start from a proposal if one exists. Enter the details, divisions and approver.
You | Upload and submit | Upload one signed PDF that authorizes the project. You can't submit without it.
Approver | Approve or reject | Confirm the checklist.
Procurement | Create or reject | Check for duplicates and confirm the checklist.
Note: Rejected? Edit the request and submit it again.
```

## Start from a proposal

This is the preferred start.

1. [Find the proposal](/docs/proposals#find-a-proposal).
2. Select the yellow briefcase button on its row.
3. Check the copied details, divisions and project value. Add what is missing.
4. Select an approver.
5. Select **Save request**.

Only an In Progress, Submitted or Awarded proposal has the button. You can submit the request before the award.

## Create a request

Only when no proposal exists.

1. Select the plus button beside **Jobs**. For a subjob, select **Create Subjob Request** on the parent project.
2. Select **Request a project without a proposal**.
3. Enter the details and divisions. Subjobs copy the parent's divisions.
4. Select an approver. The list shows approvers whose [limit](/docs/project-approvers) covers the project value.
5. Select **Save request**.

## Invoicing profile

The invoicing profile is optional. Select one only if you know who receives the client's invoices. Otherwise [procurement selects it](/docs/clients#set-the-profile-of-a-project-request).

## Upload and submit

1. Get a signed document that legally binds the company and the client.
2. Upload it as one PDF.
3. Select **Submit**.

You can use the [Project Authorization](/docs/project-authorization) or another document. The approver and procurement must accept it.

Include the rate appendix for time and materials work.

Wrong PDF? Select **Replace PDF** or **Remove PDF**.

## Approve a request

1. Open **Request Approvals**. Open the request.
2. Select **Yes** or **No** for **First Nations agreement**.
3. Confirm all checklist statements.
4. Select **Approve request**.

To decline, enter a rejection reason and select **Reject**.

Requests that you approved stay below your list, under **Approved By Me, Awaiting Job Creation**, until Procurement creates the job.

## Create the job

1. Open **Job Create Queue**. Open the request.
2. Check the request, PDF and **Duplicate-work review**.
3. Select [**Award proposal**](/docs/proposals#award-from-a-request) if shown.
4. Correct **First Nations agreement** if needed.
5. Confirm the checklist.
6. Select **Create Job**.

For [proposed rates](proposed-rates#after-approval), you can change **Rate sheet name** first.

To reject a duplicate, enter a reason. Select **Reject**.

## Change a request

1. On your request, select **Edit request**.
2. Make changes.
3. Select **Save request**, or **Save and keep editing** to stay on the form.

Submitted? Select **Recall for editing** first, until procurement creates the job.

An approver or procurement can reject it. Recall and rejection clear the approval. Change a rejected request before you resubmit.

## Delete a request

You can delete your own request if its status is Draft, Recalled or Rejected. Recall a submitted request first.

1. Open the request.
2. Select **Delete request**.
3. Select **Delete**.

Turbo removes the request and its PDF. You can't undo this.

## Request statuses

| Status               | What happens next                                   |
| -------------------- | --------------------------------------------------- |
| Draft                | You edit and submit it, or delete it.               |
| Awaiting approval    | The approver approves or rejects.                   |
| Awaiting creation    | Procurement creates the job or rejects the request. |
| Rejected or Recalled | You edit it and submit it again, or delete it.      |

The request page shows who acts next.

## Your approvals

**Approved** lists jobs and value changes you approved in the last 30 days.
