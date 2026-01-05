package sender

import "net"

type Sender struct {
	conn *net.TCPConn
}

func New(addr string) (*Sender, error) {
	raddr, _ := net.ResolveTCPAddr("tcp", addr)
	conn, err := net.DialTCP("tcp", nil, raddr)
	if err != nil {
		return nil, err
	}

	conn.SetNoDelay(true)
	conn.SetWriteBuffer(1 << 20)

	return &Sender{conn: conn}, nil
}

func (s *Sender) Send(buf []byte) error {
	_, err := s.conn.Write(buf)
	return err
}
