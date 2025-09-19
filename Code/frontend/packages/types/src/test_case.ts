export default interface TestCase {
    id: number,
    visibility: string,
    input: string,
    output: string,
    actual_output?: string,
    verdict?: string,
    error_message?: string,
}