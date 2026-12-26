package rabbitmq

import amqp "github.com/rabbitmq/amqp091-go"

func Setup(ch *amqp.Channel) error{

	err := ch.ExchangeDeclare("dlx_exchange", "direct", true, false, false, false, nil)

	if err != nil {
		return err
	}
	_, err = ch.QueueDeclare("job_dlq", true, false, false, false, nil)

	if err != nil {
		return err
	}

	err = ch.QueueBind("job_dlq", "dlx_key", "dlx_exchange", false, nil)

	if err != nil {
		return err
	}

	args := amqp.Table{
		"x-dead-letter-exchange": "dlx_exchange",
		"x-dead-letter-routing-key": "dlx_key",
	}

	_, err = ch.QueueDeclare("jobs_queue", true, false, false, false, args)

	return err
}