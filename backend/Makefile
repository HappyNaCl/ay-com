gen-users:
	@protoc \
		--proto_path=protobuf "protobuf/users.proto" \
		--go_out=services/common/genproto/users --go_opt=paths=source_relative \
  		--go-grpc_out=services/common/genproto/users --go-grpc_opt=paths=source_relative

gen-auth:
	@protoc \
		--proto_path=protobuf "protobuf/auth.proto" \
		--go_out=services/common/genproto/auth --go_opt=paths=source_relative \
  		--go-grpc_out=services/common/genproto/auth --go-grpc_opt=paths=source_relative

gen-supabase:
	@protoc \
		--proto_path=protobuf "protobuf/supabase.proto" \
		--go_out=services/common/genproto/supabase --go_opt=paths=source_relative \
  		--go-grpc_out=services/common/genproto/supabase --go-grpc_opt=paths=source_relative

gen-thread:
	@protoc \
		--proto_path=protobuf "protobuf/thread.proto" \
		--go_out=services/common/genproto/thread --go_opt=paths=source_relative \
  		--go-grpc_out=services/common/genproto/thread --go-grpc_opt=paths=source_relative

gen-inter:
	@protoc \
		--proto_path=protobuf "protobuf/interaction.proto" \
		--go_out=services/common/genproto/interaction --go_opt=paths=source_relative \
  		--go-grpc_out=services/common/genproto/interaction --go-grpc_opt=paths=source_relative

gen-notif:
	@protoc \
		--proto_path=protobuf "protobuf/notification.proto" \
		--go_out=services/common/genproto/notification --go_opt=paths=source_relative \
  		--go-grpc_out=services/common/genproto/notification --go-grpc_opt=paths=source_relative

gen-message:
	@protoc \
		--proto_path=protobuf "protobuf/message.proto" \
		--go_out=services/common/genproto/message --go_opt=paths=source_relative \
  		--go-grpc_out=services/common/genproto/message --go-grpc_opt=paths=source_relative

gen-admin: 
	@protoc \
		--proto_path=protobuf "protobuf/admin.proto" \
		--go_out=services/common/genproto/admin --go_opt=paths=source_relative \
  		--go-grpc_out=services/common/genproto/admin --go-grpc_opt=paths=source_relative

gen-community: 
	@protoc \
		--proto_path=protobuf "protobuf/community.proto" \
		--go_out=services/common/genproto/community --go_opt=paths=source_relative \
  		--go-grpc_out=services/common/genproto/community --go-grpc_opt=paths=source_relative


fresh:
	@docker compose exec user-service ./users --fresh && \
	 docker compose exec auth-service ./auth --fresh && \
	 docker compose exec notification-service ./notif --migrate && \
	 docker compose exec thread-service ./thread --fresh && \
	 docker compose exec interaction-service ./interaction --migrate && \
	 docker compose exec message-service ./message --migrate && \

run:
	@docker compose exec user-service ./users && \
	 docker compose exec auth-service ./auth && \
	 docker compose exec notification-service ./notif && \
	 docker compose exec thread-service ./thread && \
	 docker compose exec interaction-service ./interaction && \
	 docker compose exec message-service ./message



build-service:
	@docker build --build-arg SERVICE=$(s) -t $(s)-service .