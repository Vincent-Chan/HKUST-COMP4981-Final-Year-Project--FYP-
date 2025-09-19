import { StudentInfoSummary } from "./user_info"

export interface StudentList {
    students: StudentInfoSummary[],
    num_pages: number,
}