package logger

import "go.uber.org/zap"

func New() (*zap.Logger, *zap.SugaredLogger, error) {
    zl, err := zap.NewDevelopment()
    if err != nil { return nil, nil, err }
    return zl, zl.Sugar(), nil
}