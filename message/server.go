package message

import context "context"

type SampleRequestServerImpl struct{}

func (ss *SampleRequestServerImpl) SendHelloRequest(_ context.Context, req *HelloRequest) (*HelloResponse, error) {
	return &HelloResponse{Status: 1, Message: "HelloFromServer, Received Message: " + req.Message}, nil
}

func (ss *SampleRequestServerImpl) mustEmbedUnimplementedSampleRequestServer() {}
