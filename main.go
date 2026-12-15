package main

import ("fmt";  "funcoes/conta"; "funcoes/conta2";)

func main() {
	contaSoma := conta.Somar(1, 1);
	fmt.Printf("%v somado \n", contaSoma);
	contaSubtrai := conta.Subtrair(1, 1);
	fmt.Printf("%v diminuindo \n", contaSubtrai);
	contaDez := conta.SomadandoDez(2, 2);
	fmt.Printf("%v somando dez \n", contaDez);
	fmt.Printf("Meu nome seria %v \n", conta.MeuNome);
	contaMutiplicada := conta2.SomandoMutiplicando(10, 10);
	fmt.Printf("%v mutiplicado \n", contaMutiplicada);
}

