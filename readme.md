🌟 Guess It 1 🌟

📌 Instructions

This program determines a range for the next number based on the given input. The data is provided sequentially, and the program processes each number to predict the next expected range.

⚙️ Setup & Execution

✅ 1. Ensure Script Executability

Before running the test, check if script.sh has executable permissions:

chmod +x script.sh

🚀 2. Running the Tests

📥 a. Download the Tester

Download the provided zip file containing the tester and extract it. Place the student/ folder in the root directory of your project.

🖥️ b. Verify Docker Desktop

Ensure that Docker Desktop is installed and running.

🌍 c. Start the Webpage

Run the following command in the root directory to install dependencies and start the webpage on port 3000:

docker compose up --build

🌐 3. Running the Tests in Browser

Open your browser and navigate to:
🔗 http://localhost:3000

Open DevTools/Console.

Click any Test Data button to begin testing.

If prompted that another guesser is needed, modify the URL to include one of the guessers available in the ai/ folder:

?guesser=<name_of_guesser>

Example:

?guesser=big-range

Choose a test dataset and run the test.

Click Quick to skip waiting for results.

Use the Clean button to reset the display between tests.

🏆 4. Testing Requirements

You must test the following guessers:

🟡 Median

🔵 Big-Range

🟢 Average

Each guesser should be tested with:

Test1 (run 3 times)

Test2 (run 3 times)

Test3 (run 3 times)

✅ 5. Passing Criteria

For the student program to pass the audit:

It must win at least 2 out of 3 runs for each test.

This applies for each guesser category (Median, Big-Range, and Average).

🔎 Notes

Ensure that all required dependencies are installed before running tests.

Docker must be running at all times during testing.

Clear test results frequently for better visibility and performance.