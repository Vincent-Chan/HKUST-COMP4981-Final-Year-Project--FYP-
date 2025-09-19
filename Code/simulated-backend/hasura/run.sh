#!/bin/bash

# Define an array of tables
tables=(
    course
    exercise
    week
    issue
    issue_type
    major
    test_case
    topic
    user
    submission
    execution_result
    exercise_topic_relation
    user_course_relation
    user_exercise_relation
    user_major_relation
    user_topic_relation
)

# Loop through each table and run the command
for table in "${tables[@]}"; do
    hasura seed create "$table" --from-table "$table"
done