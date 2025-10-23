echo "# apt-get update -qy"
apt-get update -qy
echo

echo "# apt-get upgrade -qy"
apt-get upgrade -qy
echo

echo "# go mod download"
go mod download
echo

echo "# go install tool"
go install tool
echo

echo "# make setup"
make setup
echo
