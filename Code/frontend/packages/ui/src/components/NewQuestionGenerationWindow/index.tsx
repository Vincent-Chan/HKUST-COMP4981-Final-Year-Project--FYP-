"use client"

import { useState, useEffect } from 'react';

import { Plus, SendHorizontal, Trash2, X } from 'lucide-react';

import { Description, Dialog, DialogPanel, DialogTitle } from '@headlessui/react'
import { Input } from '@headlessui/react'
import useSWR from 'swr';
import Paice from '@paice/services/client';
import { GenerationRequestRound1 } from '@paice/types/generation_request';
import { WeekScheduleSummaryInstructor } from '@paice/types/week_schedule';
import { WeekTopicSummaryInstructor } from '@paice/types/topic';

export default function Page({ course_id, semester_id, modalOpen, setModalOpen } :
     { course_id: string, semester_id: number, modalOpen: boolean, setModalOpen: any }) {
    const {data, isLoading} = useSWR(
        ["Instructor course info", course_id, semester_id],
        ([key, courseId, semesterId]: [key: string, courseId: string, semesterId: number]) => Paice.getCourseInfoInstructor(courseId, semesterId),
        {
            suspense: true, fallbackData: Paice.getDummyCourseInfoInstructor()
        }
    )

    const MAX_AMOUNT = 50;

    const [requests, setRequests] = useState<GenerationRequestRound1[]>([]);
    const [totalAmount, setTotalAmount] = useState(0);
    const difficulties = ['Easy', 'Medium', 'Hard'];
    const topics = data.schedules.flatMap((schedule: WeekScheduleSummaryInstructor) => schedule.topics).map((topic: WeekTopicSummaryInstructor) => {
        return {
            name: topic.name,
            id: topic.id
        }
    });

    if (!modalOpen || isLoading || topics.length === 0) {
        return <></>;
    }

    const closeModal = () => {
        setModalOpen(false);
        setRequests([]);
        setTotalAmount(0);
    }

    const onSave = async () => {
        if (totalAmount > MAX_AMOUNT) {
            alert("Too many exercises.")
            return;
        }

        const res = await Paice.instructorGenerateRound1(semester_id, course_id, requests);
        if (res.ok) {
            alert("Generation request sent successfully.");
            closeModal();
        } else {
            alert("Failed to save topics, status code: " + res.status);
            throw new Error("Failed to save topics, status code: " + res.status);
        }
    }

    return (
            <div className="flex flex-col">
                <Dialog open={modalOpen} onClose={() => closeModal()} className="relative z-10">
                    <div className="fixed inset-0 bg-gray-800 bg-opacity-50 flex items-center justify-center p-4">
                        <DialogPanel className="flex flex-col w-3/4 max-w-5xl overflow-y h-3/4 min-h-96 space-y-1 border-0 bg-white p-12 rounded-lg border-gray-400">

                            <div className="flex flex-row justify-between items-center gap-x-48">
                                <div className="text-xl">Generate New Question Set</div>
                                <div className="flex flex-wrap"><button className="rounded-full shadow border border-gray-400 bg-fuchsia-300/30 hover:bg-fuchsia-400/30 place-content-center px-4 py-2 flex items-center" onClick={
                                    () => {
                                        if (requests.length < MAX_AMOUNT) {
                                            const newRow: GenerationRequestRound1 = {
                                                difficulty: 'Easy',
                                                topic_id: topics[0]!.id,
                                                amount: 0,
                                            };
                                            setRequests([...requests, newRow]);
                                        }
                                    }
                                }><Plus className="mr-2" />New Entry</button></div>
                            </div>

                            <div className="flex flex-row content-center">
                                <div className="w-1/12 justify-center items-center text-center">ID</div>
                                <div className="w-2/12 justify-center items-center text-center">Difficulty</div>
                                <div className="w-6/12 justify-center items-center text-center">Topic</div>
                                <div className="w-2/12 justify-center items-center text-center">Amount</div>
                                <div className="w-1/12 justify-center items-center text-center"></div>
                            </div>

                            <div className="overflow-y-auto min-h-0 grow">
                                {requests.map((request: GenerationRequestRound1, index: number) => (
                                <div key={index} className="flex flex-row content-center items-center border rounded-lg shadow bg-white border-gray-400 py-2 my-4">
                                    <div className="w-1/12 justify-center items-center text-center">{index + 1}</div>
                                    
                                    <div className="w-2/12 justify-center items-center text-center">
                                        <select name="difficulty" id="difficulty" className="border rounded-md border-gray-400 w-4/5 text-center" value={request.difficulty} onChange={(e) => {
                                            const updatedRequests = requests.map((req: GenerationRequestRound1, i: number) => {
                                                if (i === index) {
                                                    return { ...req, difficulty: e.target.value };
                                                }
                                                return req;
                                            });
                                            setRequests(updatedRequests);
                                        }}>
                                            {difficulties.map((difficulty: string, index: number) => (
                                                <option value={difficulty} key={index}>{difficulty}</option>
                                            ))}
                                        </select>
                                    </div>

                                    <div className="w-6/12 justify-center items-center text-center">
                                        <select name="topic" id="topic" className="border rounded-md border-gray-400 text-center w-full overflow-hidden text-ellipsis line-clamp-1" value={request.topic_id} onChange={(e) => {
                                            const updatedRequests = requests.map((req: GenerationRequestRound1, i: number) => {
                                                if (i === index) {
                                                    return { ...req, topic_id: parseInt(e.target.value) };
                                                }
                                                return req;
                                            });
                                            setRequests(updatedRequests);
                                        }}>
                                            {topics.map((topic: {name:string, id:number}, index: number) => (
                                                <option key={index} value={topic.id}>{topic.name}</option>
                                            ))}
                                        </select>
                                    </div>

                                    <div className="w-2/12 justify-center items-center text-center flex">
                                        <Input name="amount" type="text" placeholder="0" className="rounded-lg shadow border border-gray-400 bg-white px-2 my-2 w-1/2 items-center justify-center text-center flex" value={request.amount} onChange={(e) => {
                                            const updatedRequests = requests.map((req: GenerationRequestRound1, i: number) => {
                                                if (i === index) {
                                                    return { ...req, amount: parseInt(e.target.value) || 0 };
                                                }
                                                return req;
                                            });
                                            setRequests(updatedRequests);
                                            setTotalAmount(updatedRequests.reduce((acc: number, req: GenerationRequestRound1) => acc + req.amount, 0));
                                        }} />
                                    </div>

                                    <div className="w-1/12 justify-center items-center text-center">
                                        <button className="text-red-600 items-center flex" onClick={() => {
                                            const updatedRequests = requests.filter((_: GenerationRequestRound1, i: number) => i !== index);
                                            setRequests(updatedRequests);
                                            setTotalAmount(updatedRequests.reduce((acc: number, req: GenerationRequestRound1) => acc + req.amount, 0));
                                        }}><Trash2 /></button>
                                    </div>
                                </div>
                                ))}
                            </div>
                            
                            <div className="flex flex-row justify-center items-center">Requested exercises: <div className={totalAmount > MAX_AMOUNT? "text-red-500": ""}>{totalAmount} (Max: 50)</div></div>

                            <div className="flex flex-wrap justify-center items-center">
                                <button className="rounded-full shadow border border-gray-400 bg-green-300 hover:bg-green-400 place-content-center px-4 mx-10 my-2 py-2 flex justify-center items-center" onClick={onSave}><SendHorizontal className="mr-2" />Generate</button>
                                <button className="rounded-full shadow border border-gray-400 bg-slate-300/30 hover:bg-slate-400/30 place-content-center px-4 mx-10 my-2 py-2 flex justify-center items-center" onClick={() => {
                                    closeModal();
                                }}><X className="mr-2" />Cancel</button>
                            </div>

                        </DialogPanel>
                    </div>
                </Dialog>
            </div>
    )
    
}

// export default function Page({ modalOpen, setModalOpen, isLoading } : { modalOpen: boolean, setModalOpen: any, isLoading: boolean })
// {
    
//     const [requests, setRequests] = useState<any>([]);
    
//     const [ID, setID] = useState<number>(1);
    
//     const [totalAmount, setTotalAmount] = useState<number>(0);
    
//     const [difficulties, setDifficulties] = useState<string[]>(['Easy', 'Medium', 'Hard']);
    
//     const [topics, setTopics] = useState<string[]>(['Functions', 'Class', 'For Loops', 'While Loops', 'Data Types', 'Very Very Very Very Very Very Very Very Long Topic']);

//     if (isLoading) {
//         return (
//             <div className='flex items-center justify-center'>
//                 <div className='text-lg'>Loading...</div>
//             </div>
//         )
//     }
    
//     // @Jackylkk2003 this part we are not using the data from backend, maybe we are not able to use `mutate` here
//     // cause when I look at Task 133, we are using POST request here
//     const addNewRequest = () => {
//         const newRow = {
//             id: ID,
//             difficulty: '',
//             topic: '',
//             amount: '0',
//         };
      
//         setRequests([...requests, newRow]);
//         setID(ID + 1);
//     };

//     const updateRequest = (index: number, field: string, value: string) => {
//         const updatedRequests = requests.map((request: any, i: number) => {
//             if (i === index) {
//                 return { ...request, [field]: value };
//             }
//             return request;
//         });
//         setRequests(updatedRequests);
//     };

//     const removeRequest = (index: number) => {
//         const updatedRequests = requests.filter((_: any, i: number) => i !== index);
//         setRequests(updatedRequests);
//         // setID(ID - 1); // Adjust ID if necessary
//     };

//     useEffect(() => {
//         const totalAmount = requests.reduce((acc: number, request: any) => {
//             const amount = parseInt(request.amount, 10) || 0;
//             return acc + amount;
//         }, 0);
//         setTotalAmount(totalAmount);
//     }, [requests]);

//     return (
//         <>
//             <div className="flex flex-col">
//                 {/* @Jackylkk2003 Any idea to avoid using the Z index for the pop up window? */}
//                 <Dialog open={modalOpen} onClose={() => setModalOpen(false)} className="relative z-50">
//                     <div className="fixed inset-0 bg-gray-800 bg-opacity-50 flex items-center justify-center p-4">
//                         <DialogPanel className="flex flex-col w-3/4 max-w-5xl overflow-y h-3/4 min-h-96 space-y-1 border-0 bg-white p-12 rounded-lg border-gray-400">

//                             <div className="flex flex-row justify-between items-center gap-x-48">
//                                 <div className="text-xl">Generate New Question Set</div>
//                                 <div className="flex flex-wrap"><button className="rounded-full shadow border border-gray-400 bg-fuchsia-300/30 hover:bg-fuchsia-400/30 place-content-center px-4 py-2 flex items-center" onClick={addNewRequest}><Plus className="mr-2" />New Entry</button></div>
//                             </div>

//                             <div className="flex flex-row content-center">
//                                 <div className="w-1/12 justify-center items-center text-center">ID</div>
//                                 <div className="w-2/12 justify-center items-center text-center">Difficulty</div>
//                                 <div className="w-6/12 justify-center items-center text-center">Topic</div>
//                                 <div className="w-2/12 justify-center items-center text-center">Amount</div>
//                                 <div className="w-1/12 justify-center items-center text-center"></div>
//                             </div>

//                             <div className="overflow-y-scroll min-h-0 grow">
//                                 {requests.map((request: any, index: number) => (
//                                 <div key={index} className="flex flex-row content-center items-center border rounded-lg shadow bg-white border-gray-400 py-2 my-4">
//                                     <div className="w-1/12 justify-center items-center text-center">{index + 1}</div>
                                    
//                                     <div className="w-2/12 justify-center items-center text-center">
//                                         <select name="difficulty" id="difficulty" className="border rounded-md border-gray-400 w-4/5 text-center" value={request.difficulty} onChange={(e) => updateRequest(index, 'difficulty', e.target.value)}>
//                                             {difficulties.map((difficulty: string, index: number) => (
//                                                 <option value={difficulty} key={index}>{difficulty}</option>
//                                             ))}
//                                         </select>
//                                     </div>

//                                     <div className="w-6/12 justify-center items-center text-center">
//                                         <select name="topic" id="topic" className="border rounded-md border-gray-400 text-center w-full overflow-hidden text-ellipsis line-clamp-1" value={request.topic} onChange={(e) => updateRequest(index, 'topic', e.target.value)}>
//                                             {topics.map((topic: string, index: number) => (
//                                                 <option key={index} value={topic}>{topic}</option>
//                                             ))}
//                                         </select>
//                                     </div>

//                                     <div className="w-2/12 justify-center items-center text-center flex">
//                                         <Input name="amount" type="text" placeholder="" className="rounded-lg shadow border border-gray-400 bg-white px-2 my-2 w-1/2 items-center justify-center text-center flex" value={request.amount} onChange={(e) => updateRequest(index, 'amount', e.target.value)} />
//                                     </div>

//                                     <div className="w-1/12 justify-center items-center text-center">
//                                         <button className="text-red-600 items-center flex" onClick={() => removeRequest(index)}><Trash2 /></button>
//                                     </div>
//                                 </div>
//                                 ))}
//                             </div>
                            
//                             <div className="flex flex-row justify-center items-center">Requested exercises: {totalAmount} (Max: 50)</div>

//                             <div className="flex flex-wrap justify-center items-center">
//                                 <button className="rounded-full shadow border border-gray-400 bg-green-300 hover:bg-green-400 place-content-center px-4 mx-10 my-2 py-2 flex justify-center items-center"><SendHorizontal className="mr-2" />Generate</button>
//                                 <button className="rounded-full shadow border border-gray-400 bg-slate-300/30 hover:bg-slate-400/30 place-content-center px-4 mx-10 my-2 py-2 flex justify-center items-center" onClick={() => setModalOpen(false)}><X className="mr-2" />Cancel</button>
//                             </div>

//                         </DialogPanel>
//                     </div>
//                 </Dialog>
//             </div>
//         </>
//     )
// }

// @Jackylkk2003 Below is the original code of instructor new question generation window
// As this is another most complicated one among all the branched need to transplant,
// Can you help me to transplant the below architecture to the above?
// The code above is not perfect, it need more improvements

// "use client"

// import React from 'react'
// import ReactDOM from 'react-dom'

// import { useState, useEffect, SyntheticEvent } from 'react';

// import { Plus, SendHorizontal, Trash2 } from 'lucide-react';

// import { Description, Dialog, DialogPanel, DialogTitle } from '@headlessui/react'
// import { Input } from '@headlessui/react'


// export default function Page() {

//     const [requests, setRequests] = useState([]);

//     const [ID, setID] = useState(1);

//     const [totalAmount, setTotalAmount] = useState(0);


//     const addNewRequest = () => {
//         const newRow = {
//           id: ID,
//           difficulty: '',
//           topic: '',
//           amount: '',
//         };
      
//         setRequests([...requests, newRow]);
//         setID(ID + 1);
//     };

//     const updateRequest = (index, field, value) => {
//         const updatedRequests = requests.map((request, i) => {
//           if (i === index) {
//             return { ...request, [field]: value };
//           }
//           return request;
//         });
//         setRequests(updatedRequests);
//     };

//     const removeRequest = (index) => {
//         const updatedRequests = requests.filter((_, i) => i !== index);
//         setRequests(updatedRequests);
//         // setID(ID - 1); // Adjust ID if necessary
//     };

//     useEffect(() => {
//         const totalAmount = requests.reduce((acc, request) => {
//           const amount = parseInt(request.amount, 10) || 0;
//           return acc + amount;
//         }, 0);
//         setTotalAmount(totalAmount);
//       }, [requests]);

//     return (
//         <>
//             <div className="flex flex-col">
//                 <Dialog open={true} onClose={() => {false}} className="relative z-50 ">
//                     <div className="fixed inset-0 bg-gray-800 bg-opacity-50 flex items-center justify-center p-4">
//                         <DialogPanel className="w-3/4 max-w-5xl overflow-y max-h-96 space-y-4 border-0 bg-white p-12 rounded-lg border-gray-400">

//                             <div className="flex flex-row justify-between items-center gap-x-48">
//                                 <div className="text-xl">Generate New Questions</div>
//                                 <div className="flex flex-wrap"><button className="rounded-full shadow border border-gray-400 bg-transparent hover:bg-neutral-100 place-content-center px-4 my-2 py-2 flex items-center" onClick={addNewRequest}><Plus className="mr-2" />New Entry</button></div>
//                             </div>

//                             <div className="flex flex-row content-center">
//                                 <div className="w-1/12 justify-center items-center text-center">ID</div>
//                                 <div className="w-2/12 justify-center items-center text-center">Difficulty</div>
//                                 <div className="w-6/12 justify-center items-center text-center">Topic</div>
//                                 <div className="w-2/12 justify-center items-center text-center">Amount</div>
//                                 <div className="w-1/12 justify-center items-center text-center"></div>
//                             </div>

//                             <div className="overflow-y-scroll max-h-24 ">
//                                 {requests.map((request, index) => (
//                                 <div key={index} className="flex flex-row content-center items-center border rounded-lg shadow bg-white border-gray-400 py-2 my-4">
//                                     <div className="w-1/12 justify-center items-center text-center">{index + 1}</div>
//                                     <div className="w-2/12 justify-center items-center text-center">
//                                     <select name="difficulty" id="difficulty" className="border rounded-md border-gray-400 text-center" value={request.difficulty} onChange={(e) => updateRequest(index, 'difficulty', e.target.value)}>
//                                         <option value="easy">Easy</option>
//                                         <option value="medium">Medium</option>
//                                         <option value="hard">Hard</option>
//                                     </select>
//                                     </div>
//                                     <div className="w-6/12 justify-center items-center text-center">
//                                     <select name="topic" id="topic" className="border rounded-md border-gray-400 text-center w-full overflow-hidden text-ellipsis line-clamp-1" value={request.topic} onChange={(e) => updateRequest(index, 'topic', e.target.value)}>
//                                         <option value="functions">Functions</option>
//                                         <option value="class">Class</option>
//                                         <option value="forLoops">For Loops</option>
//                                         <option value="whileLoops">While Loops</option>
//                                         <option value="dataTypes">Data Types</option>
//                                         <option value="veryLongTopic">Very Very Very Very Very Very Very Very Long Topic</option>
//                                     </select>
//                                     </div>
//                                     <div className="w-2/12 justify-center items-center text-center flex">
//                                     <Input name="amount" type="text" placeholder="" className="rounded-lg shadow border border-gray-400 bg-white hover:bg-zinc-100 px-2 my-2 w-1/2 items-center justify-center text-center flex" value={request.amount} onChange={(e) => updateRequest(index, 'amount', e.target.value)} />
//                                     </div>
//                                     <div className="w-1/12 justify-center items-center text-center">
//                                     <button className="text-red-600 items-center flex" onClick={() => removeRequest(index)}><Trash2 /></button>
//                                     </div>
//                                 </div>
//                                 ))}
//                             </div>
                            
//                             <div className="flex flex-row justify-center items-center">Requested exercises: {totalAmount} (Max: 50)</div>

//                             <div className="flex flex-wrap justify-center items-center"><button className="rounded-full shadow border border-gray-400 bg-fuchsia-300/30 hover:bg-fuchsia-400/30 place-content-center px-4 my-2 py-2 flex justify-center items-center"><SendHorizontal className="mr-2" />New Entry</button></div>

//                         </DialogPanel>
//                     </div>
//                 </Dialog>
//             </div>
//         </>
//     )

// }