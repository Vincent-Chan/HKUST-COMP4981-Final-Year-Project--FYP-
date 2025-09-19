import { CourseSummary } from "./course"

export interface UserInfoSummary {
    email: string,
    name: string,
}

export interface StudentInfoSummary extends UserInfoSummary {
    id: number,
    major: string[],
}

export interface BasicInfo {
    courses: CourseSummary[],
    user: UserInfoSummary,
}