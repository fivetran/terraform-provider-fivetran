---
page_title: "Reading connection secrets from AWS Secrets Manager"
subcategory: "Getting Started"
---

# How to read connection and destination secrets from AWS Secrets Manager

With an External Secrets Manager, Fivetran reads secret fields, such as database passwords, from your own secrets store when it uses them. They are never stored in Fivetran or in the Terraform state.

-> External Secrets Managers are in Private Preview. They are available on the Business Critical plan. The API accepts only user and service account API keys, not system keys.

This guide sets up AWS Secrets Manager for a SaaS deployment and a `postgres` connection that reads its password from it. It uses the [AWS provider](https://registry.terraform.io/providers/hashicorp/aws/latest/docs).

## Store the secret in AWS

The secret holds the field value as plain text.

```hcl
resource "aws_secretsmanager_secret" "postgres_password" {
    name = "fivetran/postgres/password"
}

resource "aws_secretsmanager_secret_version" "postgres_password" {
    secret_id     = aws_secretsmanager_secret.postgres_password.id
    secret_string = var.postgres_password
}
```

## Let Fivetran read the secret

Fivetran assumes an IAM role in your AWS account. The role trusts Fivetran's AWS account, `834469178297`, with your Fivetran account ID as the external ID. The `fivetran_account` data source returns that ID.

```hcl
data "fivetran_account" "current" {
}

data "aws_iam_policy_document" "fivetran_trust" {
    statement {
        actions = ["sts:AssumeRole"]
        principals {
            type        = "AWS"
            identifiers = ["arn:aws:iam::834469178297:root"]
        }
        condition {
            test     = "StringEquals"
            variable = "sts:ExternalId"
            values   = [data.fivetran_account.current.account_id]
        }
    }
}

resource "aws_iam_role" "fivetran_secrets" {
    name               = "fivetran-secrets"
    assume_role_policy = data.aws_iam_policy_document.fivetran_trust.json
}

data "aws_iam_policy_document" "fivetran_read_secrets" {
    statement {
        actions   = ["secretsmanager:GetSecretValue", "secretsmanager:DescribeSecret"]
        resources = [aws_secretsmanager_secret.postgres_password.arn]
    }
}

resource "aws_iam_role_policy" "fivetran_read_secrets" {
    role   = aws_iam_role.fivetran_secrets.id
    policy = data.aws_iam_policy_document.fivetran_read_secrets.json
}
```

## Create the External Secrets Manager

```hcl
resource "fivetran_external_secrets_manager" "aws" {
    type = "AWS_SECRET_MANAGER"
    name = "aws_secrets"

    config = {
        role_arn = aws_iam_role.fivetran_secrets.arn
    }

    depends_on = [aws_iam_role_policy.fivetran_read_secrets]
}
```

Fivetran doesn't check the role when the External Secrets Manager is created. It assumes the role when a connection or destination reads a secret.

## Read the connection password from it

`external_secrets_keys_config` maps each field to the key of its secret. For AWS Secrets Manager, use the secret ARN: with a secret name, Fivetran may not find the secret's region.

```hcl
resource "fivetran_connection_v2" "postgres" {
    service                  = "postgres"
    group_id                 = fivetran_group.group.id
    destination_schema_names = "FIVETRAN_NAMING"

    config = {
        host = "db.example.com"
        port = 5432
        user = "fivetran"
    }

    external_secrets_manager_id = fivetran_external_secrets_manager.aws.id
    external_secrets_keys_config = {
        password = aws_secretsmanager_secret.postgres_password.arn
    }

    depends_on = [aws_secretsmanager_secret_version.postgres_password]
}
```

`fivetran_destination_v2` takes the same two attributes for its `config` fields.

## Notes

- A field can't be set both in `external_secrets_keys_config` and in `config`, `auth` or their `_secrets` attributes.
- While `external_secrets_manager_id` is set, every field that can be read from an External Secrets Manager and has a value must be in `external_secrets_keys_config`. Removing a field from the map clears it.
- To rotate a secret, update it in AWS. Terraform and Fivetran don't need to change.
- To stop using the External Secrets Manager, remove both attributes and set the fields in `config` or `config_secrets` in the same apply.
