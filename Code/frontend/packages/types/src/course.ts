import { WeekScheduleSummaryInstructor, WeekScheduleSummaryStudent } from "./week_schedule"
import { CourseStatistics } from "./statistics";

export interface CourseInfoInstructor {
    schedules: WeekScheduleSummaryInstructor[],
    summary: CourseSummary,
}

export interface CourseSummary {
    course_code: string,
    id: number,
    name: string
}

export interface CourseSummaryInstructor extends CourseSummary {
    statistics: CourseStatistics,
}

export interface CourseInfoStudent {
    schedules: WeekScheduleSummaryStudent[],
    summary: CourseSummary,
}