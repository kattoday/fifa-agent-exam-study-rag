terraform {
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 6.0"
    }
    pinecone = {
      source  = "pinecone-io/pinecone"
      version = "~> 0.1"
    }
  }
}

provider "aws" {
  region = "us-east-1"
}

provider "pinecone" {
  # Key from: export PINECONE_API_KEY="xxx"
}

# --- PINECONE INDEX ---
resource "pinecone_index" "fifa_index" {
  name      = "fifa-agent-study-index"
  dimension = 1024
  metric    = "cosine"
  spec = {
    serverless = {
      cloud  = "aws"
      region = "us-east-1"
    }
  }
}

# --- S3 BUCKET ---
resource "aws_s3_bucket" "rag_data" {
  bucket_prefix = "fifa-rag-study-data-"
  force_destroy = true
}

resource "aws_s3_bucket_public_access_block" "rag_data_access" {
  bucket = aws_s3_bucket.rag_data.id
  block_public_acls       = true
  block_public_policy     = true
  ignore_public_acls      = true
  restrict_public_buckets = true
}

# --- IAM ROLE & POLICIES ---
resource "aws_iam_role" "bedrock_kb_role" {
  name = "fifa-rag-bedrock-role"
  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Action = "sts:AssumeRole"
      Effect = "Allow"
      Principal = { Service = "bedrock.amazonaws.com" }
    }]
  })
}

# Minimal policy to allow Bedrock to work
resource "aws_iam_role_policy" "bedrock_policy" {
  name = "fifa-rag-policy"
  role = aws_iam_role.bedrock_kb_role.id
  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Action = ["s3:GetObject", "s3:ListBucket"]
        Effect = "Allow"
        Resource = [aws_s3_bucket.rag_data.arn, "${aws_s3_bucket.rag_data.arn}/*"]
      },
      {
        Action = "bedrock:InvokeModel"
        Effect = "Allow"
        Resource = "arn:aws:bedrock:us-east-1::foundation-model/amazon.titan-embed-text-v2:0"
      },
      {
        Action = "secretsmanager:GetSecretValue"
        Effect = "Allow"
        Resource = "arn:aws:secretsmanager:us-east-1:992878410915:secret:fifa-rag-pinecone-api-key-EwO8Tm"
      }
    ]
  })
}

# --- BEDROCK KNOWLEDGE BASE ---
resource "aws_bedrockagent_knowledge_base" "fifa_kb" {
  name     = "fifa-agent-study-kb"
  role_arn = aws_iam_role.bedrock_kb_role.arn

  knowledge_base_configuration {
    type = "VECTOR"
    vector_knowledge_base_configuration {
      embedding_model_arn = "arn:aws:bedrock:us-east-1::foundation-model/amazon.titan-embed-text-v2:0"
      embedding_model_configuration {
        bedrock_embedding_model_configuration {
          dimensions = 1024
        }
      }
    }
  }

  storage_configuration {
    type = "PINECONE"
    pinecone_configuration {
      connection_string      = "https://fifa-agent-study-index-unxqvq7.svc.aped-4627-b74a.pinecone.io"
      credentials_secret_arn = "arn:aws:secretsmanager:us-east-1:992878410915:secret:fifa-rag-pinecone-api-key-EwO8Tm"
      field_mapping {
        text_field     = "text"
        metadata_field = "metadata"
      }
    }
  }
}

# --- DATA SOURCE ---
resource "aws_bedrockagent_data_source" "fifa_ds" {
  knowledge_base_id = aws_bedrockagent_knowledge_base.fifa_kb.id
  name              = "fifa-study-material-source"
  data_source_configuration {
    type = "S3"
    s3_configuration {
      bucket_arn = aws_s3_bucket.rag_data.arn
    }
  }
  vector_ingestion_configuration {
    chunking_configuration {
      chunking_strategy = "HIERARCHICAL"
      hierarchical_chunking_configuration {
        level_configuration { max_tokens = 1500 }
        level_configuration { max_tokens = 300 }
        overlap_tokens = 60
      }
    }
  }
}

# --- OUTPUTS ---
output "bucket_name" { value = aws_s3_bucket.rag_data.id }
output "kb_id"       { value = aws_bedrockagent_knowledge_base.fifa_kb.id }
output "ds_id"       { value = aws_bedrockagent_data_source.fifa_ds.data_source_id }

