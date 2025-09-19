import pandas as pd
import random

# load the excel file
file_path = "Hasura temp seed record.xlsx"
excel_file = pd.read_excel(file_path)

# read data from 'exercise' sheet
exercise_data = pd.read_excel(file_path, sheet_name='exercise', engine='openpyxl', header=0)

exercise_ids = []
visibility = []
visibility_choice = ['visible', 'hidden']
for index, row in exercise_data.iterrows():
    if row['status'] != 'not_started':
        for _ in range(random.randint(0, 5)):
            exercise_ids.append(row['id'])
            visibility.append(random.choice(visibility_choice))

# write the data to submissions.txt
with open('test_cases.txt', 'w') as f:
    f.write("exercise_id\n")
    for exercise_id in exercise_ids:
        f.write(f"{exercise_id}\n")
    f.write('\n')
    f.write("visibility\n")
    for v in visibility:
        f.write(f"{v}\n")