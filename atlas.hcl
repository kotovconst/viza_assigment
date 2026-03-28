// Atlas configuration file
variable "postgres_dev_url" {
  type    = string
  default = "docker://postgres/15/dev?search_path=public"
}

env "local" {
  src = "file://db/schema/schema.sql"
  dev = var.postgres_dev_url
  url = "postgres://pismo:pismo_pass@postgres:5432/pismo_transactions?sslmode=disable"

  migration {
    dir = "file://db/migrations"
    format = atlas
  }

  format {
    migrate {
      diff = "{{ sql . \"  \" }}"
    }
  }
}

env "dev" {
  url = "postgres://pismo:pismo_pass@localhost:5435/pismo_transactions?search_path=public&sslmode=disable"
  dev = var.postgres_dev_url

  migration {
    dir = "file://db/migrations"
  }
}

env "prod" {
  url = "postgres://pismo:pismo_pass@localhost:5432/pismo_prod?search_path=public&sslmode=disable"
  dev = var.postgres_dev_url

  migration {
    dir = "file://db/migrations"
  }
}

env "test" {
  url = "postgres://pismo_test:pismo_test_pass@localhost:5436/pismo_test?search_path=public&sslmode=disable"
  dev = var.postgres_dev_url

  migration {
    dir = "file://db/migrations"
  }
}