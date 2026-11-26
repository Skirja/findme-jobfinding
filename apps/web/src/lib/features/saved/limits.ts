// The saved-search limit without the zod schema: the save action of a job shows on public
// pages, which load no form validation (NFR-107).

/** The name limit of `SavedSearchCreate` (contracts/openapi/job/saved.yaml). */
export const NAME_MAX = 100;
