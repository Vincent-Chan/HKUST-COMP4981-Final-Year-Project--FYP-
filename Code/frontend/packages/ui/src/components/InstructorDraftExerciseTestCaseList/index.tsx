"use client"

import { useState } from 'react'
import { Plus, Trash } from 'lucide-react';
import { Input, Textarea } from '@headlessui/react'

import TestCase from '@paice/types/test_case';
import TestCaseListBuilder from '../TestCaseListBuilder';

export default function InstructorDraftExerciseTestCaseList({ testCases, setTestCases, isLoading }: {
    testCases: TestCase[],
    setTestCases: (testCases: TestCase[]) => void,
    isLoading: boolean,
}) {

    const [selectedTestCase, setSelectedTestCase] = useState(0);

    const addTestCase = () => {
        setTestCases([...testCases, {
            id: -1,
            visibility: "visible",
            input: '',
            output: '',
        }])
    }

    const deleteTestCase = () => {
        const oldSelectedTestCase = selectedTestCase;
        if (selectedTestCase === testCases.length - 1) {
            setSelectedTestCase(testCases.length === 1 ? 0 : testCases.length - 2);
        }
        setTestCases(testCases.filter((_, index) => index !== oldSelectedTestCase));
    }

    const getButtonStyles = (buttonValue: number) => {
        const visibleTestCaseStyles = "flex flex-row flex-wrap hover:bg-zinc-100 text-zinc-700 mx-1.5 my-1 rounded-t-lg rounded-b-lg px-2 py-1.5 items-center justify-center w-full";
        const hiddenTestCaseStyles = "flex flex-row flex-wrap hover:bg-zinc-100 text-zinc-400 mx-1.5 my-1 rounded-t-lg rounded-b-lg px-2 py-1.5 items-center justify-center w-full";

        const selectedVisibleTestCaseActiveStyles = "flex flex-row flex-wrap bg-cyan-200 hover:bg-cyan-300 text-blue-700 shadow-inner mx-1.5 my-1 rounded-t-lg rounded-b-lg px-2 py-1.5 items-center justify-center w-full";
        const selectedHiddenTestCaseActiveStyles = "flex flex-row flex-wrap bg-cyan-100 hover:bg-cyan-200 text-blue-400 shadow-inner mx-1.5 my-1 rounded-t-lg rounded-b-lg px-2 py-1.5 items-center justify-center w-full";

        // when the visible test case button is selected
        if (selectedTestCase === buttonValue && testCases[buttonValue]!.visibility === "visible") {
            return `${selectedVisibleTestCaseActiveStyles}`;
        }

        // when the hidden test case button is selected
        else if (selectedTestCase === buttonValue && testCases[buttonValue]!.visibility === "hidden") {
            return `${selectedHiddenTestCaseActiveStyles}`
        }

        // when the test case is visible (not selected)
        else if (testCases[buttonValue]!.visibility === "visible") {
            return `${visibleTestCaseStyles}`;
        }

        // when the test case is hidden (not selected)
        else if (testCases[buttonValue]!.visibility === "hidden") {
            return `${hiddenTestCaseStyles}`;
        }

        else {
            return `${visibleTestCaseStyles}`;
        }

    };

    const setVisibility = (newVis: string) => {
        const newTestCases = structuredClone(testCases);
        newTestCases[selectedTestCase]!.visibility = newVis;
        setTestCases(newTestCases);
    }

    if (isLoading) {
        return (
            <div className='flex items-center justify-center'>
                <div className='text-lg'>Loading...</div>
            </div>
        )
    }

    return (
        <TestCaseListBuilder
            testCaseList={
                <div className="flex flex-col overflow-y-auto w-full pr-1">
                    {testCases.map((_, index) => (
                        <div className="flex flex-wrap items-center justify-center" key={index + 1}>
                            <button
                                className={getButtonStyles(index)}
                                onClick={() => { setSelectedTestCase(index) }}
                            >
                                Case {index + 1}
                            </button>
                        </div>
                    ))}

                    <div className="flex flex-wrap">
                        <button
                            className="grow bg-green-300 hover:bg-green-400 text-black rounded-full mx-1.5 my-1 px-2 py-1.5 flex items-center justify-center"
                            onClick={() => { addTestCase() }}
                        >
                            <Plus className="mr-2" />Add New
                        </button>
                    </div>
                </div>
            }
            testCase={testCases.length == 0 ? (
                <div className='grow flex items-center justify-center'>
                    <div className='text-lg'>No test cases added yet</div>
                </div>
            ) : (
                <div className='grow flex-col justify-start h-50 overflow-y-auto'>
                    <div className="flex flex-row mt-2 mb-4">
                        <div className='flex flex-wrap w-auto px-2'>Set as visible test case?</div>

                        <div className="flex w-auto flex-row px-8 space-x-4">
                            <div className="space-x-2">
                                <input type="radio" name="visibility" value="yes" checked={testCases[selectedTestCase]!.visibility === "visible"} onChange={() => setVisibility("visible")}></input>
                                <label>Yes</label>
                            </div>

                            <div className="space-x-2">
                                <input type="radio" name="visibility" value="no" checked={testCases[selectedTestCase]!.visibility === "hidden"} onChange={() => setVisibility("hidden")}></input>
                                <label>No</label>
                            </div>
                        </div>
                    </div>



                    <div className='w-full px-2'>Input</div>
                    <Textarea name="testCaseInputs" rows={1} placeholder="Enter the inputs" value={testCases[selectedTestCase]!.input} onChange={
                        (e) => {
                            const newTestCases = structuredClone(testCases);
                            newTestCases[selectedTestCase]!.input = e.target.value;
                            setTestCases(newTestCases);
                        }
                    } className='flex justify-between w-[95%] border border-zinc-300 bg-transparent hover:bg-neutral-200 shadow-lg rounded-lg ms-2 me-2 mt-1 mb-4 px-2 py-2' />

                    <div className='w-full px-2'>Expected Output</div>
                    <Textarea name="testCaseOutput" rows={1} placeholder="Enter the outputs" value={testCases[selectedTestCase]!.output} onChange={
                        (e) => {
                            const newTestCases = structuredClone(testCases);
                            newTestCases[selectedTestCase]!.output = e.target.value;
                            setTestCases(newTestCases);
                        }
                    } className='flex justify-between w-[95%] border border-zinc-300 bg-transparent hover:bg-neutral-200 shadow-lg rounded-lg ms-2 me-2 mt-1 mb-4 px-2 py-2' />

                    <div className='w-full flex justify-center'><button className="flex bg-red-200 hover:bg-red-300 border border-gray-400 text-black rounded-full mx-1.5 my-1 px-4 py-1.5 items-center justify-center" onClick={() => { deleteTestCase() }}><Trash className="mr-2" />Delete This Test Case</button></div>
                </div>
            )}
        />
    )

}