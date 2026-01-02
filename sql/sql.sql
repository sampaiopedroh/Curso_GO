CREATE DATABASE IF NOT EXISTS devbook;
USE devbook;

DROP TABLE IF EXISTS usuarios;

CREATE TABLE usuarios(
	id int AUTO_INCREMENT PRIMARY KEY,
	nome varchar(50) NOT NULL,
    nick varchar(50) NOT NULL unique,
	email varchar(50) NOT NULL unique,
    senha varchar(20) NOT NULL,
    criado_em timestamp default current_timestamp()
) ENGINE=INNODB;