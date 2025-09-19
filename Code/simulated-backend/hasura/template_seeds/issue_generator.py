import pandas as pd
import random

# load the excel file
file_path = "Hasura temp seed record.xlsx"
excel_file = pd.read_excel(file_path)

# read data from 'user_exercise_relation' sheet
user_exercise_relation_data = pd.read_excel(file_path, sheet_name='user_exercise_relation', engine='openpyxl', header=0)

user_ids = []
exercise_ids = []
for index, row in user_exercise_relation_data.iterrows():
    if row['status'] != 'not_started' and random.randint(0, 3) == 0:
        user_ids.append(row['user_id'])
        exercise_ids.append(row['exercise_id'])

# write the data to submissions.txt
with open('issues.txt', 'w') as f:
    f.write("user_id\n")
    for user_id in user_ids:
        f.write(f"{user_id}\n")
    f.write('\n')
    f.write("exercise_id\n")
    for exercise_id in exercise_ids:
        f.write(f"{exercise_id}\n")