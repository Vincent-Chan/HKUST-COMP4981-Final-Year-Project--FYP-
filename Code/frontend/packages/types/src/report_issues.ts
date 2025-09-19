export interface ReportIssues {
    description: string,
    issue_type_id: number,
}

export enum ReportIssueType {
    INAPPROPRIATE_QUESTION = 1,
    WRONG_QUESTION = 2,
    INCORRECT_TEST_CASES = 3,
    INCORRECT_SAMPLE_SOLUTION = 4,
    OTHERS = 5,
}