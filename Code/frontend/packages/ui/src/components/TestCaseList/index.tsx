"use client"
import { CircleCheckBig, CircleDashed, Dices, CircleAlert, Lock, Dot, Eye, X, Check } from 'lucide-react'
import TestCase from '@paice/types/test_case'
// import Link from 'next/link'
import Paice from '@paice/services/client'

// import { Submissions } from './csr'
import useSWR from 'swr'
import { useState } from 'react'

import { PanelGroup, Panel, PanelResizeHandle } from "react-resizable-panels";

import React from 'react';

import { Description, Dialog, DialogPanel, DialogTitle } from '@headlessui/react'
import TestCaseListBuilder from '../TestCaseListBuilder'

export default function TestCaseTab({ testCases }: {
    testCases: TestCase[],
}) {
    const [selectedTestCaseIndex, setSelectedTestCaseIndex] = useState(0);

    const getButtonStyles = (buttonValue: number) => {
        const visibleTestCaseStyles = "flex flex-row flex-wrap hover:bg-zinc-100 text-zinc-700 mx-1.5 my-1 rounded-t-lg rounded-b-lg px-2 py-1.5 items-center justify-center w-full";
        const hiddenTestCaseStyles = "flex flex-row flex-wrap hover:bg-zinc-100 text-zinc-400 mx-1.5 my-1 rounded-t-lg rounded-b-lg px-2 py-1.5 items-center justify-center w-full";

        const selectedVisibleTestCaseActiveStyles = "flex flex-row flex-wrap bg-cyan-200 hover:bg-cyan-300 text-blue-700 shadow-inner mx-1.5 my-1 rounded-t-lg rounded-b-lg px-2 py-1.5 items-center justify-center w-full";
        const selectedHiddenTestCaseActiveStyles = "flex flex-row flex-wrap bg-cyan-100 hover:bg-cyan-200 text-blue-400 shadow-inner mx-1.5 my-1 rounded-t-lg rounded-b-lg px-2 py-1.5 items-center justify-center w-full";

        // when the visible test case button is selected
        if (selectedTestCaseIndex === buttonValue && testCases[buttonValue]!.visibility === "visible") {
            return `${selectedVisibleTestCaseActiveStyles}`;
        }

        // when the hidden test case button is selected
        else if (selectedTestCaseIndex === buttonValue && testCases[buttonValue]!.visibility === "hidden") {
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

    const testCasePassOrFailStyle = (verdict: string) => {

        const passStyle = "mr-2 text-green-500 w-8 h-8"
        const failStyle = "mr-2 text-red-500 w-8 h-8"

        if (verdict === "passed") {
            return `${passStyle}`
        }
        else {
            return `${failStyle}`
        }
    };
    // whether to show the reveal all hidden test case popup window
    const [showRevealHiddenTestCaseValue, setRevealHiddenTestCaseValue] = useState(false);

    const [showAllHiddenTestCases, setShowAllHiddenTestCases] = useState(false);

    // show the pop-up modal window of reveal all test cases
    const handleShowRevealHiddenTestCaseWindow = () => {
        setRevealHiddenTestCaseValue(true);
    }

    // when clicking the "No" button in the pop-up modal window of reveal all test cases
    const handleCancelRevealHiddenTestCaseWindow = () => {
        setRevealHiddenTestCaseValue(false);
    }

    // when clicking the "Yes" button in the pop-up modal window of reveal all test cases
    const handleCloseRevealHiddenTestCaseWindow = () => {
        setShowAllHiddenTestCases(true);
        setRevealHiddenTestCaseValue(false);
    }

    const selectedTestCase = testCases[selectedTestCaseIndex];

    // <div className="flex flex-col overflow-y-auto w-[24%] max-w-sm min-w-24">
    //     {visibleTestCases.map((visibleTestCase) => (
    //         <button
    //             key={visibleTestCase} // Use a unique key for each button
    //             className={getButtonStyles(visibleTestCase)}
    //             onClick={() => { setValue(visibleTestCase) }}
    //         >
    //             <Dot className={testCasePassOrFailStyle(expectedOutput[visibleTestCase - 1], actualOutput[visibleTestCase - 1])} />Case {visibleTestCase}
    //         </button>
    //     ))}

    //     {/* all the remaining hidden test caases */}
    //     {hiddenTestCases.map((hiddenTestCase) => (
    //         <button
    //             key={hiddenTestCase} // Use a unique key for each button
    //             className={getButtonStyles(hiddenTestCase)}
    //             onClick={() => { setValue(hiddenTestCase) }}>
    //             <Dot className={testCasePassOrFailStyle(expectedOutput[hiddenTestCase - 1], actualOutput[hiddenTestCase - 1])} />Case {hiddenTestCase}
    //         </button>
    //     ))}
    // </div>



    return (<TestCaseListBuilder
        testCaseList={testCases.map((_, index) => (
            <div className="flex flex-wrap items-center justify-center" key={index + 1}>
                <button
                    className={getButtonStyles(index)}
                    onClick={() => { setSelectedTestCaseIndex(index) }}
                >
                    {(testCases[index]!.verdict !== undefined) && <Dot className={testCasePassOrFailStyle(testCases[index]!.verdict!)} />}
                    Case {index + 1}
                </button>
            </div>
        ))}
        testCase={
            <div>
                {
                    (selectedTestCase === undefined) && (
                        <div>
                            Select a test case
                        </div>
                    )
                }
                {
                    (selectedTestCase !== undefined && (selectedTestCase!.visibility === "visible" || showAllHiddenTestCases)) && (
                        <div className='flex flex-grow flex-col justify-start h-50 overflow-y-auto'>

                            {/* for showing the user pass or fail the current test case */}
                            {selectedTestCase?.verdict === 'correct' && <div className='w-full px-2 py-4 text-2xl text-green-500'>Pass</div>}
                            {selectedTestCase?.verdict === 'incorrect' && <div className='w-full px-2 py-4 text-2xl text-red-500'>Fail</div>}

                            <div className='w-full px-2'>Input</div>
                            <div className='flex flex-col justify-between w-auto bg-zinc-300 shadow-lg rounded-lg ms-2 me-2 mt-1 mb-4 px-2 py-2 font-mono transition-all duration-150 ease-linear'>
                                {selectedTestCase!.input.split('\n').map((line, index) => (
                                    <div key={index}>{line}</div>
                                ))}
                            </div>

                            <div className='w-full px-2'>Expected Output</div>
                            <div className='flex flex-col justify-between w-auto bg-zinc-300 shadow-lg rounded-lg ms-2 me-2 mt-1 mb-4 px-2 py-2 font-mono transition-all duration-150 ease-linear'>
                                {selectedTestCase!.output.split('\n').map((line, index) => (
                                    <div key={index}>{line}</div>
                                ))}
                            </div>

                            {selectedTestCase?.actual_output !== undefined && (<><div className='w-full px-2'>Your Output</div>
                                <div className='flex flex-col justify-between w-auto bg-zinc-300 shadow-lg rounded-lg ms-2 me-2 mt-1 mb-4 px-2 py-2 font-mono transition-all duration-150 ease-linear'>
                                    {selectedTestCase!.actual_output.split('\n').map((line, index) => (
                                        <div key={index}>{line}</div>
                                    ))}
                                </div></>)}

                            {selectedTestCase?.error_message !== undefined && (<><div className='w-full px-2'>Error</div>
                                <div className='flex flex-col justify-between w-auto bg-zinc-300 shadow-lg rounded-lg ms-2 me-2 mt-1 mb-4 px-2 py-2 font-mono transition-all duration-150 ease-linear'>
                                    {selectedTestCase!.error_message.split('\n').map((line, index) => (
                                        <div key={index}>{line}</div>
                                    ))}
                                </div></>)}
                        </div>
                    )
                }
                {
                    (selectedTestCase !== undefined && selectedTestCase!.visibility === "hidden" && !showAllHiddenTestCases) &&
                    <div className='flex flex-grow flex-col justify-center items-center h-50 overflow-y-auto'>
                        <Lock className="size-32 stroke-[#c8ced4] items-center py-2" />
                        <div className="w-full px-2 py-2 items-center justify-center text-center">This test case is currently hidden.</div>
                        <div className="w-full px-2 py-2 items-center justify-center text-center">Do you want to unlock all hidden test cases?</div>
                        <button onClick={handleShowRevealHiddenTestCaseWindow} className="w-fit mx-auto my-2 rounded-full border border-gray-400 bg-fuchsia-300/30 hover:bg-fuchsia-400/30 text-black px-4 py-1.5 flex items-center justify-center">
                            <Eye className="mr-1" />
                            Show All Hidden Test Cases
                        </button>
                    </div>
                }
                <Dialog open={showRevealHiddenTestCaseValue} onClose={handleCancelRevealHiddenTestCaseWindow} className="relative">
                    <div className="fixed inset-0 bg-gray-800 bg-opacity-50 flex items-center justify-center p-4 z-10">
                        <DialogPanel className="max-w-5xl space-y-4 border-0 bg-white p-12 rounded-lg border-gray-400">
                            <DialogTitle className="font-bold">Show All Hidden Test Cases?</DialogTitle>
                            <Description>Do you want to see all hidden test cases?</Description>
                            <div className="flex gap-4 justify-evenly h-12">
                                <button onClick={handleCancelRevealHiddenTestCaseWindow} className="flex flex-row justify-center items-center h-8 rounded-full border border-gray-400 bg-gray-400/50 hover:bg-gray-500/50 place-content-center px-4 my-2">
                                    <X className="mr-1" />
                                    No
                                </button>
                                <button onClick={handleCloseRevealHiddenTestCaseWindow} className="flex flex-row justify-center items-center h-8 rounded-full border border-gray-400 bg-lime-400/50 hover:bg-lime-500/50 place-content-center px-4 my-2">
                                    <Check className="mr-1" />
                                    Yes
                                </button>
                            </div>
                        </DialogPanel>
                    </div>
                </Dialog>
            </div>
        }
    />)

    // return (
    //     <div className='flex flex-col md:flex-row h-full'>

    //         <div className="flex flex-col overflow-y-auto w-[15%] max-w-sm min-w-24">
    //             {visibleTestCases.map((visibleTestCase) => (
    //                 <button
    //                     key={visibleTestCase} // Use a unique key for each button
    //                     className={getButtonStyles(visibleTestCase)}
    //                     onClick={() => { setValue(visibleTestCase) }}
    //                 >
    //                     Case {visibleTestCase}
    //                 </button>
    //             ))}

    //             {/* all the remaining hidden test caases */}
    //             {hiddenTestCases.map((hiddenTestCase) => (
    //                 <button
    //                     key={hiddenTestCase} // Use a unique key for each button
    //                     className={getButtonStyles(hiddenTestCase)}
    //                     onClick={() => { setValue(hiddenTestCase) }}>
    //                     Case {hiddenTestCase}
    //                 </button>
    //             ))}
    //         </div>

    //         {/* the gray separator line */}
    //         <div className="w-px bg-gray-300 mx-2"></div> {/* Adjust width and color as needed */}

    //         {((Number(value) <= noVisibleTestCases) || ((Number(value) > noVisibleTestCases) && showAllHiddenTestCases === true))
    //             && (
    //                 <div className='flex flex-grow flex-col justify-start h-50 overflow-y-auto'>
    //                     <div className='w-full px-2'>Input =</div>
    //                     <div className='flex flex-col justify-between w-auto bg-zinc-300 shadow-lg rounded-lg ms-2 me-2 mt-1 mb-4 px-2 py-2 transition-all duration-150 ease-linear'>
    //                         {selectedInput.split('\n').map((line, index) => (
    //                             <div key={index}>{line}</div>
    //                         ))}
    //                     </div>

    //                     <div className='w-full px-2'>Expected Output =</div>
    //                     <div className='flex flex-col justify-between w-auto bg-zinc-300 shadow-lg rounded-lg ms-2 me-2 mt-1 mb-4 px-2 py-2 transition-all duration-150 ease-linear'>
    //                         {selectedExpectedOutput.split('\n').map((line, index) => (
    //                             <div key={index}>{line}</div>
    //                         ))}
    //                     </div>

    //                     {/* 
    //                 <div className='w-full px-2'>Your Output =</div>
    //                 <div className='flex flex-col justify-between w-auto bg-zinc-300 shadow-lg rounded-lg ms-2 me-2 mt-1 mb-4 px-2 py-2 transition-all duration-150 ease-linear'>
    //                     {selectedActualOutput.split('\n').map((line, index) => (
    //                         <div key={index}>{line}</div>
    //                     ))}
    //                 </div> 
    //                 */}
    //                 </div>
    //             )}

    //         {(Number(value) > noVisibleTestCases) && showAllHiddenTestCases === false && (
    //             <div className='flex flex-grow flex-col justify-center items-center h-50 overflow-y-auto'>
    //                 <Lock className="size-32 stroke-[#c8ced4] items-center py-2" />
    //                 <div className="w-full px-2 py-2 items-center justify-center text-center">This test case is currently hidden.</div>
    //                 <div className="w-full px-2 py-2 items-center justify-center text-center">Do you want to unlock all hidden test cases?</div>
    //                 <button onClick={handleShowRevealHiddenTestCaseWindow} className="w-fit mx-auto my-1  rounded-t-lg rounded-b-lg border border-gray-400 bg-fuchsia-300/30 hover:bg-fuchsia-400/30 text-[#000000] px-2 py-1.5 flex items-center justify-center">
    //                     Show All Hidden Test Cases
    //                 </button>
    //             </div>
    //         )}

    //         <Dialog open={showRevealHiddenTestCaseValue} onClose={handleCancelRevealHiddenTestCaseWindow} className="relative z-75">
    //             <div className="fixed inset-0 bg-gray-800 bg-opacity-50 flex items-center justify-center p-4">
    //                 <DialogPanel className="max-w-5xl space-y-4 border-0 bg-white p-12 rounded-lg border-gray-400">
    //                     <DialogTitle className="font-bold">Show All Hidden Test Cases?</DialogTitle>

    //                     <Description>Do you want to see all hidden test cases?</Description>

    //                     <div className="flex gap-4 justify-evenly">
    //                         <button onClick={handleCancelRevealHiddenTestCaseWindow} className="rounded-lg border border-gray-400 bg-[#d3d3d3] hover:bg-[#a8a8a8] place-content-center px-4 my-2">
    //                             No
    //                         </button>
    //                         <button onClick={handleCloseRevealHiddenTestCaseWindow} className="rounded-lg border border-gray-400 bg-lime-400/50 hover:bg-lime-500/50 place-content-center px-4 my-2">
    //                             Yes
    //                         </button>
    //                     </div>
    //                 </DialogPanel>
    //             </div>
    //         </Dialog>
    //     </div>
    // )
}
