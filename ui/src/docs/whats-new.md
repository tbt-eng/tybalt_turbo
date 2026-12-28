# What's new

This page is for people who already know Turbo and want a high-level view of recent changes. For details, or to learn how to use Turbo, see the [other Help pages](/docs/start-here).

## December 13 to 19, 2026 (to 1059d6a2)

### Time

- In the last week of the payroll year, you can now claim PPTO and vacation from that year. (v0.3.282)

## December 6 to 12, 2026 (to fd27de0b)

### Time and expenses

- If you approve time sheets and will be away, you can choose a **Cover** to receive your staff's time sheets and expenses. Select **Do Not Accept Submissions** on your profile. HR and admins can do this for you. (v0.3.281)
- Turbo also moves the time sheets and expenses that wait for you to your cover. A banner on every page shows who covers. (v0.3.281)
- If your manager has a cover, Turbo tells you who received your time sheet or expense. (v0.3.281)

### Expenses

- Committers can filter the **Commit Queue** by payment type. Turbo keeps the filter after each commit. (v0.3.277)
- A committed expense now shows who committed it and when. (v0.3.278)

### Rate sheets

- Procurement can't deactivate a rate sheet while a project request that uses it waits for approval or job creation. Turbo lists those requests. (v0.3.279)

### Approval limits

- HR now sets the limits of PO approvers and project approvers. Admins can see the limits but can't change them. (v0.3.280)

## November 29 to December 5, 2026 (to b02f6f82)

### Purchase orders

- You can approve your own small PO: a Capital PO with no job, or a Project PO with a job, below the no-PO limit. Turbo sets you as its **Approver**. (v0.3.261, v0.3.265, v0.3.266)
- A PO has an optional **Scope of Services**. The vendor sees it on the printed PO, and a revision can change it. (v0.3.261)
- A printed PO shows no amount unless you tick **Show authorized amount**. (v0.3.275)
- A vendor can have a default currency. Turbo fills it in on a new PO or expense. Select the pin beside **Total** to set it. (v0.3.271)

### Expenses

- After a commit, Turbo can offer to close the expense's Recurring or Cumulative PO. Select **Close PO** or **Keep open**. (v0.3.264)

### Jobs

- If your division isn't on a job, select **Propose this division**. The job's manager, its alternate manager or procurement decides in **Division Proposals**. (v0.3.273)
- Jobs and project requests now list their divisions without hours. (v0.3.267)

### Project requests

- **Project Approvers** under **Business** shows everyone each project approver and their limit. (v0.3.259, v0.3.262)
- Admins can set the **Project Approval Limit** in a person's admin profile. (v0.3.263)
- A project request has an optional **Scope of Services**, which prints on the Project Authorization. Notes are now **Internal notes** and don't print. (v0.3.261)
- The approver, not the requester, now answers **First Nations agreement**. Procurement can correct the answer when it creates the job. (v0.3.272)

### Clients

- The **Jobs** tab of a client has a **Filter jobs** box. It searches as the jobs list does. (v0.3.260)

### Absorb

- The **Reason** on an absorb proposal is now optional. (v0.3.268)

### Printed documents

- Printed POs, rate sheets and Project Authorizations now have one look and need fewer pages. (v0.3.269)

## November 22 to 28, 2026 (to 4ef4103e)

### Forms

- Forms mark each required field with a red \*. A project request marks the fields that you need before you submit. (v0.3.236)

### Time

- On **Sheets**, select the download button beside **Help** to download all your time entries as a CSV file. (v0.3.233)

### Purchase orders

- The owner of a PO can now close or cancel it. Turbo asks you to confirm first, because you can't undo it. (v0.3.230)
- PO lists label POs **Stale**, **Expiring** or **Expired**. Only payables staff see the **Stale** and **Expiring (Recurring)** lists. (v0.3.231)
- PO details show every expense of the PO, not only the first 20. (v0.3.240)

### Project requests

- The request page is now read only. Select **Edit request** to change it. **Save and keep editing** saves and stays on the form. (v0.3.245)
- The request page says who acts next. It links to the client, the contacts and the rate sheet. (v0.3.246)
- You can submit a request before procurement awards its proposal. Procurement selects **Award proposal** on the request before it creates the job. (v0.3.246, v0.3.254)
- The invoicing profile is optional on requests and projects. Procurement can set it on a request in the **Job Create Queue**. (v0.3.248)
- A new request copies the division hours of its proposal or parent job. (v0.3.247)
- Procurement can add a client, contact or job owner with the green plus button beside the field. (v0.3.227)
- Select **Remove PDF** to remove a wrong PDF from your request. (v0.3.244)
- **Approved** on **Project Requests** shows approvers the jobs and value changes that they approved in the last 30 days. (v0.3.237)
- Printed Project Authorizations now list the payment methods that the client can use. (v0.3.253)
- The PDF button beside **Project value** opens the PDF in a new tab. The value history opens the PDF of each earlier value. (v0.3.247)

### Jobs

- **Job Reports** in the menu holds the job reports, such as **Stale Jobs** and **No Invoicing Profile**. (v0.3.249)
- The job search finds a client's alias. (v0.3.250)

### Clients

- On a client's page, select the count of jobs and requests beside a contact or invoicing profile to list them. (v0.3.238)
- Procurement can delete an unused invoicing profile, or replace one with another of the client's profiles. (v0.3.239, v0.3.244)
- If another contact has the same email, Turbo names the client of that contact. (v0.3.252)
- Clients no longer show a business development lead. (v0.3.226)

### Absorb

- Anyone can propose an absorb of duplicate clients, contacts or vendors. Staff with absorb access review it in **Absorb Proposals**. (v0.3.232, v0.3.234)
- Staff with absorb access can find probable duplicate clients and vendors. Select the absorb icon beside the search bar on **Clients** or **Vendors**. (v0.3.241, v0.3.242)
- **History** on **Absorb Actions** shows each committed absorb for 90 days, with who absorbed it. (v0.3.241)

### Accounts

- When someone deactivates an account, Turbo signs that person out at once. (v0.3.255)

## November 15 to 21, 2026 (to f482f482)

### Project requests

- If no active rate sheet has the client's rates, you can propose new rates in a project request. Start from an active sheet and change the rates. The approver approves them with the request. (v0.3.201, v0.3.203, v0.3.204, v0.3.208)
- Select **Find by rates** in a project request to list the active sheets that have the rates you know. (v0.3.215, v0.3.216)
- The plus button beside **Jobs** now starts every new project. It offers **Create a proposal**, **Find the proposal** and **Request a project without a proposal**. (v0.3.206, v0.3.218)
- You can print a Project Authorization for signature when its proposed rates have a rate for every role. The printout keeps the agreement with the signatures. (v0.3.207, v0.3.209)
- Procurement's **Duplicate-work review** lists exact matches and the client's open projects with an award or time in the last year. (v0.3.220)

### Rate sheets

- Each rate sheet now has a code, such as 2026-11-00004. Lists, pickers and printed pages show it. The name is optional. (v0.3.205)
- Admins and staff with revision access can **Rename** a rate sheet, or clear its name. (v0.3.205)
- You can search for a rate sheet by job number or client. The clipboard icon beside a code copies it. A sheet's page lists its **Jobs and clients**. (v0.3.210, v0.3.211, v0.3.212, v0.3.214)
- **Client details** lists the rate sheets of the client's jobs. (v0.3.213, v0.3.214)
- Admins can **Delete** an inactive rate sheet that no job or project request uses or has used. (v0.3.219, v0.3.220)
- **Rate Sheets** is now in the menu for admins and for staff who can create or approve project requests. (v0.3.220)

### Computers

- Staff who manage computers, and admins, can see each Windows computer and its last user in **Computers**. They can assign, retire and un-retire a computer, and see **Logins** and **Raw Logins**. (v0.3.222, v0.3.223, v0.3.224)

### Menu

- The eye button next to your email address now shows every link in the menu. You still can't use features that you don't have access to. (v0.3.206)

## November 8 to 14, 2026 (to d558cf5c)

### Help

- You can now ask Help a question in plain words. It answers from Turbo's docs and code, and it knows your own limits and settings. Type the question in the Help search bar and select **Ask Help**, or use the box on the home page. (v0.3.176, v0.3.178, v0.3.198)
- The Help search bar shows matching sections as you type. Help has new pages on reviewing time, finding and printing POs, child POs, committing expenses, profiles and rate sheets. More screens have a **Help** button. (v0.3.176, v0.3.187, v0.3.189, v0.3.190, v0.3.193, v0.3.194, v0.3.197)

### Time

- Approvers can select **Share with another manager** on **Pending My Approval**, **Approved By Me** and a time sheet's details. (v0.3.176)
- On **Pending My Approval**, **Approved By Me** and **Shared with Me**, a **Rejected** time sheet shows who rejected it, when and why. (v0.3.176)

### Purchase orders

- **Revise** replaces **Revise Total**. It can also change the description, division, category or job of your Active PO. You can't revise a PO that a PO group created. (v0.3.188, v0.3.189)
- Payables staff can't convert a One-Time PO to Cumulative if its expenses are more than its total. (v0.3.184)
- On a PO in another currency, Turbo converts the fixed overspend amount from Canadian dollars to the PO's currency. (v0.3.176)

### Expenses

- The expense **Tracking** week page and the expense form show the currency of each amount. (v0.3.176)
- All payables staff can open an expense from **Settlement** with **View**. (v0.3.176)
- Turbo no longer counts an edited expense twice against the total of a Cumulative PO. (v0.3.176)

### Project requests

- You can delete your own project request while it is Draft, Recalled or Rejected. Select **Delete request**. (v0.3.172)
- On **Approvals**, approvers see the requests that they approved until procurement creates the job. (v0.3.175)

### Rate sheets

- A project can now have a rate sheet for each period. Turbo prices each time entry by the rate sheet in effect on its date. Procurement staff with revision access can select **New period** in the job's **Rate sheets** section. (v0.3.197)
- Admins can select **Move projects** to move active projects on older revisions to the latest revision. Earlier time keeps its price. (v0.3.199)
- Turbo won't save a rate sheet with the same rates as another active sheet. While you edit, it lists active sheets with almost the same rates. (v0.3.191, v0.3.192)
- **Duplicates** on **Rate Sheets** groups sheets with the same rates. Admins, and staff with both absorb access and revision access, can absorb them into one sheet. (v0.3.194)
- Admins can **Rename** a rate sheet. All of its revisions get the new name. (v0.3.191)

## November 1 to 7, 2026 (to 47c7396e)

- Every new project and subjob now starts as a project request. An approver checks it, then procurement creates the job. (v0.3.125)
- **Help** now has guides to Turbo, and many screens link to the matching guide. (v0.3.159, v0.3.162, v0.3.163, v0.3.164, v0.3.168)
- You can change the total or currency of an Active PO that you created, if it has no expenses or child POs. Select **Revise Total**. The PO needs approval again and keeps its number. (v0.3.161, v0.3.166)
- PO details now show actions as labelled buttons, such as **Approve** and **Reject**, instead of icons. (v0.3.166)
- Staff with PO group access can use **PO Groups** to create one PO for each of many staff from a template and a CSV file. Each PO still needs approval. (v0.3.154)
- Procurement now confirms a checklist before **Create Job**, and can **Reject** a project request with a reason. (v0.3.160, v0.3.165)
- The project request form now has the same search boxes and labels as the job form. (v0.3.167)
- **Value Approvals** and the **Project Requests** lists now look like the PO and expense approval lists. (v0.3.155)

## October 25 to 31, 2026 (to 5c35b0a0)

- Date fields now start on your device's date. In the evening, forms no longer show tomorrow's date. (v0.3.150)
- The **Stale** PO list has an **Expense only** filter. (v0.3.151)
- You can close a project that has no contact or manager. (v0.3.152)
- You can charge time and costs to a Corporate branch job without Corporate branch access. (v0.3.153)

## October 18 to 24, 2026 (to 9e3446ea)

- **Branch Hours** shows branch managers the hours that staff worked between branches. (v0.3.148)
- After you approve or reject an expense, Turbo opens the next expense that waits for you. (v0.3.147)
- A value change correction can keep its PDF. (v0.3.146)
- Admins can link older subjobs to their project with **Adopt subjobs**. (v0.3.149)
- An expense that exactly fills a PO now saves. (v0.3.144)

## October 11 to 17, 2026 (to d71196b6)

- **My Reimbursements** shows what payroll repaid you on each pay day. (v0.3.124)
- A project's value now changes only with approval. Procurement selects **Propose new value**, and the approver uses **Value Approvals**. (v0.3.125, v0.3.135, v0.3.136)
- Procurement can move a project to another client with **Change Client**. (v0.3.132, v0.3.133, v0.3.134)
- The job details page has a new layout, and **Close project** works on any Active project. (v0.3.139)
- Job details now show a client's alias. (v0.3.125)
- Client details now show the divisions with committed time. (v0.3.141)
- Turbo hides **Delete** for clients and vendors that are in use. (v0.3.130, v0.3.131)
- A PO that Turbo closes now shows when and why. (v0.3.143)

## October 4 to 10, 2026 (to b378bc5a)

- Each client now has one workspace for its details, contacts, invoicing profiles, jobs and notes. (v0.3.118)
- A client can have an alias, and each invoicing profile selects the name to bill. (v0.3.122)
- **Copy to tomorrow** copies an Allowance or Mileage expense. (v0.3.120)
- **Time Off** shows if each person is hourly or salaried. (v0.3.119)
- Turbo now counts Recurring PO payments by calendar date. (v0.3.121)

## September 27 to October 3, 2026 (to 2c738950)

- **WIP** compares your active projects by value used. Branch managers and KPI staff can also see branch and division views. (v0.3.114, v0.3.115)
- **PO Approvers** shows approval limits to PO approvers and staff with report access. (v0.3.112, v0.3.113)
- An Active project now needs a completion date and a value. The completion date can't come before the award date. (v0.3.116)
- You can print a PO with a lower amount, and with tax or shipping as extra. (v0.3.117)
