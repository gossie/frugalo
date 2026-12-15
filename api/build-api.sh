echo "generate API for backend"
cd ../backend
rm accountsapi/accounts.api.gen.go
rm userapi/user.api.gen.go
go generate ./...

echo "generate API for frontend"
cd ../frontend
rm -r src/api
npm run api

echo "finished API generation"