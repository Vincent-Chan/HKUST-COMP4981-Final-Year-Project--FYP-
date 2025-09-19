import pandas as pd
import os

# if the file 'seeds' not exists, create it
if not os.path.exists('seeds'):
    os.makedirs('seeds')

# load the excel file
file_path = "Hasura temp seed record.xlsx"
excel_file = pd.read_excel(file_path)


### add value to 'language' table ###
with open("seeds/01_language.sql", "w") as f:
    f.write("SET check_function_bodies = false;\n")
    f.write("INSERT INTO public.language (id, name, created_at, updated_at) VALUES (2, 'C++', '2024-07-24 17:03:34.315545+00', '2024-07-24 17:03:34.315545+00');\n")
    f.write("INSERT INTO public.language (id, name, created_at, updated_at) VALUES (3, 'Java', '2024-07-24 17:03:34.315545+00', '2024-07-24 17:03:34.315545+00');\n")
    f.write("INSERT INTO public.language (id, name, created_at, updated_at) VALUES (4, 'Math', '2024-07-24 17:03:34.315545+00', '2024-07-24 17:03:34.315545+00');\n")
    f.write("INSERT INTO public.language (id, name, created_at, updated_at) VALUES (5, 'Flutter', '2024-07-24 17:03:34.315545+00', '2024-07-24 17:03:34.315545+00');\n")
    f.write("INSERT INTO public.language (id, name, created_at, updated_at) VALUES (6, 'Sth', '2024-07-24 17:03:34.315545+00', '2024-07-24 17:03:34.315545+00');\n")
    f.write("INSERT INTO public.language (id, name, created_at, updated_at) VALUES (7, 'Chinese', '2024-07-24 17:03:34.315545+00', '2024-07-24 17:03:34.315545+00');\n")
    f.write("INSERT INTO public.language (id, name, created_at, updated_at) VALUES (8, 'English', '2024-07-24 17:03:34.315545+00', '2024-07-24 17:03:34.315545+00');\n")
    f.write("INSERT INTO public.language (id, name, created_at, updated_at) VALUES (9, 'R', '2024-07-24 17:03:34.315545+00', '2024-07-24 17:03:34.315545+00');\n")
    f.write("SELECT pg_catalog.setval('public.language_id_seq', 9, true);\n")

### process table 'user' ###
# read data from the table
user_data = pd.read_excel(file_path, sheet_name='user', engine='openpyxl', header=0)

# sort by last update time
user_data = user_data.sort_values(by='updated_at', ascending=True)

# write the data to sql file
with open("seeds/02_user.sql", "w") as f:
    f.write("SET check_function_bodies = false;\n")
    for index, row in user_data.iterrows():
        f.write(f"INSERT INTO public.user (id, name, email, created_at, updated_at) VALUES ({row['id']}, '{row['name']}', '{row['email']}', '{row['created_at']}', '{row['updated_at']}');\n")
    f.write(f"SELECT pg_catalog.setval('public.user_id_seq', {len(user_data)}, true);")


### process table 'major' ###
# read data from the table
major_data = pd.read_excel(file_path, sheet_name='major', engine='openpyxl', header=0)

# sort by last update time
major_data = major_data.sort_values(by='updated_at', ascending=True)

# write the data to sql file
with open("seeds/03_major.sql", "w") as f:
    f.write("SET check_function_bodies = false;\n")
    for index, row in major_data.iterrows():
        f.write(f"INSERT INTO public.major (name, created_at, updated_at) VALUES ('{row['name']}', '{row['created_at']}', '{row['updated_at']}');\n")


### process table 'user_major_relation' ###
# read data from the table
user_major_relation_data = pd.read_excel(file_path, sheet_name='user_major_relation', engine='openpyxl', header=0)

# sort by last update time
user_major_relation_data = user_major_relation_data.sort_values(by='updated_at', ascending=True)

# write the data to sql file
with open("seeds/04_user_major_relation.sql", "w") as f:
    f.write("SET check_function_bodies = false;\n")
    for index, row in user_major_relation_data.iterrows():
        f.write(f"INSERT INTO public.user_major_relation (user_id, major_name, created_at, updated_at) VALUES ({row['user_id']}, '{row['major_name']}', '{row['created_at']}', '{row['updated_at']}');\n")


### process table 'course' ###
# read data from the table
course_data = pd.read_excel(file_path, sheet_name='course', engine='openpyxl', header=0)

# sort by last update time
course_data = course_data.sort_values(by='updated_at', ascending=True)

# write the data to sql file
with open("seeds/05_course.sql", "w") as f:
    f.write("SET check_function_bodies = false;\n")
    for index, row in course_data.iterrows():
        f.write(f"INSERT INTO public.course (id, course_code, name, language_id, semester, created_at, updated_at) VALUES ({row['id']}, '{row['course_code']}', '{row['name']}', {row['language_id']}, '{row['semester']}', '{row['created_at']}', '{row['updated_at']}');\n")
    f.write(f"SELECT pg_catalog.setval('public.course_id_seq', {len(course_data)}, true);")


### process table 'user_course_relation' ###
# read data from the table
user_course_relation_data = pd.read_excel(file_path, sheet_name='user_course_relation', engine='openpyxl', header=0)

# sort by last update time
user_course_relation_data = user_course_relation_data.sort_values(by='updated_at', ascending=True)

# write the data to sql file
with open("seeds/06_user_course_relation.sql", "w") as f:
    f.write("SET check_function_bodies = false;\n")
    for index, row in user_course_relation_data.iterrows():
        f.write(f"INSERT INTO public.user_course_relation (user_id, course_id, role, created_at, updated_at) VALUES ({row['user_id']}, {row['course_id']}, '{row['role']}', '{row['created_at']}', '{row['updated_at']}');\n")


### process table 'week' ###
# read data from the table
week_data = pd.read_excel(file_path, sheet_name='week', engine='openpyxl', header=0)

# sort by last update time
week_data = week_data.sort_values(by='updated_at', ascending=True)

# write the data to sql file
with open("seeds/07_week.sql", "w") as f:
    f.write("SET check_function_bodies = false;\n")
    for index, row in week_data.iterrows():
        f.write(f"INSERT INTO public.week (id, course_id, week_no, created_at, updated_at) VALUES ({row['id']}, {row['course_id']}, {row['week_no']}, '{row['created_at']}', '{row['updated_at']}');\n")
    f.write(f"SELECT pg_catalog.setval('public.week_id_seq', {len(week_data)}, true);")


### process table 'topic' ###
# read data from the table
topic_data = pd.read_excel(file_path, sheet_name='topic', engine='openpyxl', header=0)

# sort by last update time
topic_data = topic_data.sort_values(by='updated_at', ascending=True)

# write the data to sql file
with open("seeds/08_topic.sql", "w") as f:
    f.write("SET check_function_bodies = false;\n")
    for index, row in topic_data.iterrows():
        f.write(f"INSERT INTO public.topic (id, name, week_id, \"order\", created_at, updated_at) VALUES ({row['id']}, '{row['name']}', {row['week_id']}, {row['order']}, '{row['created_at']}', '{row['updated_at']}');\n")
    f.write(f"SELECT pg_catalog.setval('public.topic_id_seq', {len(topic_data)}, true);")


### process table 'exercise' ###
# read data from the table
exercise_data = pd.read_excel(file_path, sheet_name='exercise', engine='openpyxl', header=0)

# sort by last update time
exercise_data = exercise_data.sort_values(by='updated_at', ascending=True)

# write the data to sql file
with open("seeds/09_exercise.sql", "w") as f:
    f.write("SET check_function_bodies = false;\n")
    for index, row in exercise_data.iterrows():
        row['name'] = row['name'].replace("'", "''")
        f.write(f"INSERT INTO public.exercise (id, status, name, difficulty, question_no, created_at, updated_at) VALUES ({row['id']}, '{row['status']}', '{row['name']}', '{row['difficulty']}', {row['question_no']}, '{row['created_at']}', '{row['updated_at']}');\n")
    f.write(f"SELECT pg_catalog.setval('public.exercise_id_seq', {len(exercise_data)}, true);")


### process table 'exercise_topic_relation' ###
# read data from the table
exercise_topic_relation_data = pd.read_excel(file_path, sheet_name='exercise_topic_relation', engine='openpyxl', header=0)

# sort by last update time
exercise_topic_relation_data = exercise_topic_relation_data.sort_values(by='updated_at', ascending=True)

# write the data to sql file
with open("seeds/10_exercise_topic_relation.sql", "w") as f:
    f.write("SET check_function_bodies = false;\n")
    for index, row in exercise_topic_relation_data.iterrows():
        f.write(f"INSERT INTO public.exercise_topic_relation (exercise_id, topic_id, created_at, updated_at) VALUES ({row['exercise_id']}, {row['topic_id']}, '{row['created_at']}', '{row['updated_at']}');\n")


### process table 'user_topic_relation' ###
# read data from the table
user_topic_relation_data = pd.read_excel(file_path, sheet_name='user_topic_relation', engine='openpyxl', header=0)

# sort by last update time
user_topic_relation_data = user_topic_relation_data.sort_values(by='last_attempt', ascending=True)

# write the data to sql file
with open("seeds/11_user_topic_relation.sql", "w") as f:
    f.write("SET check_function_bodies = false;\n")
    for index, row in user_topic_relation_data.iterrows():
        f.write(f"INSERT INTO public.user_topic_relation (user_id, topic_id, last_attempt) VALUES ({row['user_id']}, {row['topic_id']}, '{row['last_attempt']}');\n")


### process table 'test_case' ###
# read data from the table
test_case_data = pd.read_excel(file_path, sheet_name='test_case', engine='openpyxl', header=0)

# sort by last update time
test_case_data = test_case_data.sort_values(by='updated_at', ascending=True)

# write the data to sql file
with open("seeds/12_test_case.sql", "w") as f:
    f.write("SET check_function_bodies = false;\n")
    for index, row in test_case_data.iterrows():
        f.write(f"INSERT INTO public.test_case (id, exercise_id, visibility, created_at, updated_at) VALUES ({row['id']}, {row['exercise_id']}, '{row['visibility']}', '{row['created_at']}', '{row['updated_at']}');\n")
    f.write(f"SELECT pg_catalog.setval('public.test_case_id_seq', {len(test_case_data)}, true);")


### process table 'issue' ###
# read data from the table
issue_data = pd.read_excel(file_path, sheet_name='issue', engine='openpyxl', header=0)

# sort by last update time
issue_data = issue_data.sort_values(by='updated_at', ascending=True)

# write the data to sql file
with open("seeds/13_issue.sql", "w") as f:
    f.write("SET check_function_bodies = false;\n")
    for index, row in issue_data.iterrows():
        f.write(f"INSERT INTO public.issue (id, user_id, exercise_id, issue_type_id, created_at, updated_at) VALUES ({row['id']}, {row['user_id']}, {row['exercise_id']}, {row['issue_type_id']}, '{row['created_at']}', '{row['updated_at']}');\n")
    f.write(f"SELECT pg_catalog.setval('public.issue_id_seq', {len(issue_data)}, true);")


### process table 'user_exercise_relation' ###
# read data from the table
user_exercise_relation_data = pd.read_excel(file_path, sheet_name='user_exercise_relation', engine='openpyxl', header=0)

# sort by last update time
user_exercise_relation_data = user_exercise_relation_data.sort_values(by='updated_at', ascending=True)

# write the data to sql file
with open("seeds/14_user_exercise_relation.sql", "w") as f:
    f.write("SET check_function_bodies = false;\n")
    for index, row in user_exercise_relation_data.iterrows():
        f.write(f"INSERT INTO public.user_exercise_relation (user_id, exercise_id, status, created_at, updated_at) VALUES ({row['user_id']}, {row['exercise_id']}, '{row['status']}', '{row['created_at']}', '{row['updated_at']}');\n")


### process table 'submission' ###
# read data from the table
submission_data = pd.read_excel(file_path, sheet_name='submission', engine='openpyxl', header=0)

# sort by last update time
submission_data = submission_data.sort_values(by='updated_at', ascending=True)

# write the data to sql file
with open("seeds/15_submission.sql", "w") as f:
    f.write("SET check_function_bodies = false;\n")
    for index, row in submission_data.iterrows():
        f.write(f"INSERT INTO public.submission (id, user_id, exercise_id, status, created_at, updated_at) VALUES ({row['id']}, {row['user_id']}, {row['exercise_id']}, '{row['status']}', '{row['created_at']}', '{row['updated_at']}');\n")
    f.write(f"SELECT pg_catalog.setval('public.submission_id_seq', {len(submission_data)}, true);")