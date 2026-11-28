cd frontend
npm ci
npm run build
cd ..
go build -o bin/msm ./cmd/msm
go build -tags server -o bin/msm-server ./cmd/msm
GOOS=windows go build -tags -ldflags="-H windowsgui" -o bin/msm.exe ./cmd/msm
GOOS=windows go build -tags server -o bin/msm-server.exe ./cmd/msm
