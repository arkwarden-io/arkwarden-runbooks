variable "bucket" {
  type = string
}

resource "aws_db_subnet_group" "main" {
  name = "main"
}

resource "aws_db_instance" "main" {
  identifier           = "main"
  db_subnet_group_name = aws_db_subnet_group.main.name
  password             = "do-not-record-this"
}
