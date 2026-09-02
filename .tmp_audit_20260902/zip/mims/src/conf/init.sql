
use mysql;
update user  set  authentication_string = PASSWORD("biliver@12345!") where user ='root';
flush privileges;
