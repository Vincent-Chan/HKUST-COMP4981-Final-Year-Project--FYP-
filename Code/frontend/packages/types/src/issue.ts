// Task 129
export interface IssuePage {
	issues: IssueSummary[],
	num_pages: number
}

// Task 129
export interface IssueSummary {
	description: string,
	id: number,
	issue_type: string,
	report_time: string,
	reporter: string,
}