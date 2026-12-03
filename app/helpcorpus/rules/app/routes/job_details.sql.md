<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/job_details.sql","sha256":"3ce3146ef721dc4d56f362637824391416fcbc42cfebdaae2de596b8748936df","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/job_details.sql

## Job details load one job by its id

Lines 1-3

Asked as: open one job by id; job record not showing; fetch a single job; job lookup returns nothing

The job details query returns one job, the job whose id is given. It gathers the related client, contact, managers, branch, rate sheet and proposal records in the same query.

## Job details carry basic job fields as stored

Lines 4-14

Asked as: job status and location; imported job flag; client PO number on job; job number and description

Job details show the number, description, status, location, authorizing document, client PO and client reference number as stored on the job. They also show whether the job was imported (_imported, shown as imported).

## Job details show the parent job number for a subjob

Lines 9-10

Asked as: parent job number; subjob shows no parent; which job is the parent; parent of a subjob

For a subjob, job details show the number of its parent job (parent_number). A job with no parent has no parent number.

## Job details show client, contact and job owner

Lines 15-29

Asked as: client name on job; job owner name missing; contact name on job; who owns this job

Job details show the client's name and alias, the contact's given name and surname, and the job owner's name and alias. The job owner is a client record (job_owner).

## Job details show manager and alternate manager names

Lines 21-26

Asked as: job manager name; alternate manager missing; who manages this job; backup manager on job

Job details show the given name and surname of the job's manager and of its alternate manager (alternate_manager).

## Job details show the proposal behind a project

Lines 30-32

Asked as: proposal behind project; project from proposal id; First Nations answer on project; proposal number for project

For a project that came from a proposal, job details show the proposal's id and number. The First Nations agreement answer (fn_agreement) appears with the job.

## First Nations answer history comes from the initial approval attachment

Lines 33-47

Asked as: who set First Nations answer; FN agreement set by; First Nations date blank; FN answer after request deleted

The job details show who last set the First Nations answer (fn_agreement_set, fn_agreement_set_by_name) and when. Turbo reads both from the job's attachment marked as the initial approval (initial_approval = 1). The initial approval keeps them after the project request is deleted. A job with no such attachment shows them blank.

## Job details show award and completion dates

Lines 48-49

Asked as: project award date; project completion date; award date missing; finish date on project

Job details show the project award date and the project completion date as stored on the job.

## Job details show invoicing profile and invoice contact

Lines 50-54

Asked as: invoicing profile on job; invoice contact email blank; invoice instructions missing; billing profile for job

The job details show the name of the job's invoicing profile (invoicing_information), its invoice instructions, and the name and email of the profile's contact. A job with no invoicing profile shows these blank.

## Job details show who created the request and the job

Lines 55-58

Asked as: who created the request; job creator name; request submitted date; when job creation finished

The job details show the names of the person who created the project request (request_creator) and of the person who created the job (created_by). They also show the dates the request was created and submitted and when job creation was completed.

## Job details show proposal dates and values

Lines 59-65

Asked as: proposal value on job; outstanding balance on job; time and materials flag; proposal opening date

Job details show the proposal opening date, the proposal submission due date, the proposal value and the project value. They also show the time and materials flag (time_and_materials), the outstanding balance and the outstanding balance date.

## Job details show branch and rate sheet

Lines 66-72

Asked as: branch code on job; rate sheet revision; job branch name; which rate sheet applies

Job details show the job's branch code and name. They also show the rate sheet's code, name and revision.

## Job details list linked projects, subjobs and categories

Lines 73-87

Asked as: linked projects list empty; subjobs of a job; job categories shown; child jobs of job

The job details list the projects that have this job as their proposal, the subjobs that have it as their parent, and the job's categories. Each list is empty ('[]') when there are none.

## Job details list divisions with their hours

Lines 88-102

Asked as: divisions and hours on job; hours by division; time allocation missing hours; job hours show zero

The job details list the job's time allocations: each division (id, code, name) with its hours. Turbo shows missing hours as 0. Only allocations whose division still exists are listed. The list is empty when the job has no allocations.

## Job details show related records even when they are missing

Lines 103-117

Asked as: job blank fields missing record; job shows no client; empty fields on job details; job details with no contact

The job details return the job even when its parent, proposal, client, contact, managers, job owner, branch, rate sheet or invoicing profile is not set or not found. The fields for the missing record are blank. The query returns nothing only when no job matches the id.
