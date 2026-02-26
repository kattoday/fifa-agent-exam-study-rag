# ⚽ FIFA Agent Exam RAG Assistant

A high-performance **Retrieval-Augmented Generation (RAG)** system built with **Go 1.22.2** and **AWS Bedrock** to provide instant, legally accurate answers for the **March 2025 FIFA Football Agent Regulations**.



## 🚀 Project Overview
This project automates the ingestion of complex FIFA legal documents (808+ pages) into a searchable vector database. It utilizes **Hierarchical Chunking** (1500-token parent / 300-token child split) to ensure the AI maintains broad legal context while capturing specific regulatory "fine print."

### Key Features
* **Infrastructure as Code:** Fully managed via Terraform (S3, IAM, Bedrock Knowledge Base).
* **Vector Search:** Integrated with **Pinecone Serverless** for low-latency similarity search.
* **Validation Suite:** A custom Go-based testing framework that asserts 5 critical regulatory questions (10% fee caps, "Sporting Just Cause" thresholds, and March 2025 updates).
* **Cost Management:** Optimized for a "Study & Destroy" workflow to keep AWS/Pinecone costs at nearly $0.00.

---

## 🛠️ Technical Stack
* **Language:** Go 1.22.2 (AWS SDK for Go v1.x)
* **LLM:** Claude 3 Haiku (via Amazon Bedrock)
* **Vector DB:** Pinecone (Serverless)
* **Infrastructure:** Terraform 1.7+
* **Environment:** Optimized for Termux / Linux CLI

---

## 🧪 Validation Results (5/5 Passed)
The system successfully passed the following automated test cases in the `validator.go` suite:

| Test Case | Status | Regulatory Insight Verified |
| :--- | :---: | :--- |
| **Service Fee Caps** | ✅ | Confirmed the **10% cap** for permitted dual representation. |
| **Minor Representation** | ✅ | Detected the **6-month approach window** and guardian consent rules. |
| **Clearing House** | ✅ | Verified the **30-day payment deadline** for training rewards. |
| **Sporting Just Cause** | ✅ | Identified the **<10% match appearance** threshold for termination. |
| **Exam Languages** | ✅ | Confirmed **German** was added in the March 2025 update. |



---

## 📖 How to Use

### 1. Provision Infrastructure
```bash

cd terraform
terraform apply -auto-approve

2. Ingest Data
Upload your FIFA PDFs to the S3 bucket created by Terraform, then trigger the ingestion job:

aws bedrock-agent start-data-source-sync-job \
  --data-source-id <YOUR_DS_ID> \
  --knowledge-base-id <YOUR_KB_ID>

3. Run Validation Suite

cd test
go run validator.go

🏗️ Future Roadmap
[ ] Interactive CLI Assistant: Fix chat.go type mapping for real-time interactive querying.
[ ] Lambda Auto-Ingest: Trigger Bedrock sync automatically upon S3 file upload.
[ ] Source Attribution: Display the specific page number and document name for every AI answer.

⚠️ Teardown & Cost Management
To avoid ongoing costs for the Pinecone Index or Bedrock Data Source, always run:

terraform destroy -auto-approve


Pro-Tip: If the Knowledge Base enters a DELETE_UNSUCCESSFUL state during teardown,
delete it via the AWS CLI or Console first (ensure you uncheck 
"Delete data from vector store") before destroying the Pinecone index.

🏁 Project Status: PAUSED
This project is currently in a verified, "teared-down" state.
All infrastructure is defined in HCL (HashiCorp Configuration Language) for instant redeployment.

# To resume:
# 1. terraform apply
# 2. Upload PDFs to S3
# 3. Start Sync Job

