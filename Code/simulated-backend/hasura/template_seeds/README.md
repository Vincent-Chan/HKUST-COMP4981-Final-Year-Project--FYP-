# Introduction

This folder is to provide synthetic data to load into the database.

There are a few things you can do to modify the generated data.

# Setup
Create virtual environment and execute
```
pip install -r requirements.txt
```

# Functions
## 1. Generate timestamp

You can execute
```
python timestamp_generator.py -n <number of timestamps to generate>
```
To generate list of ordered timestamps. The outputs are stored in `timestamps.txt`.

If you want to randomize their order, you can do
```
python timestamp_generator.py -n <number of timestamps to generate> -r
```
This is useful for filling the value for `updated_at` field which mimic the behaviour of data update.

## 2. Generate sql files

You can execute 
```
python sql_generator.py
```
to generate the sql files needed for adding data to the database. The generated files are stored in `./seeds`.

You can then copy the generated files into `../temporary_seeds/default` to add the data into the database.

### Note
1. The data are read from the `Hasura temp seed recoed.xlsx` file. If you want to modify the data to be added into the database, you can make a copy of the excel file in Google Drive's `HKUST FYP/Documentations/Hasura temp seed recoed.xlsx`, modify the data as you need, and replace the provided excel file in this folder.

2. If there are changes in the database structure, please add/delete the corresponding column/sheet in the excel file, and modify `sql_generator.py` as needed.

3. This entire folder is gitignored, so you can change whatever you want. (Update: currently only the `seeds` folder is gitignored. I'm finding ways to make the modification on the excel and generator files more convenient)