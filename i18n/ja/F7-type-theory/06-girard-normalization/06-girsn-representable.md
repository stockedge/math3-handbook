---
title: 「システム F が計算するもの」
---

システム F の閉じた項 $F : \mathrm{Nat} \to \mathrm{Nat}$ は自然数の関数を定義します。@thm:girsn-girard、@thm:sysf-subject-reduction、@thm:sysf-church-rosser により、$F\,\overline{n}$ は $\mathrm{Nat}$ のちょうど 1 つの閉じた正規項に縮小され、@prop:sysf-booleans はこれらの項をリストします。この項が各 $n$ に対する数値 $\overline{f(n)}$ である場合、項 $F$ は関数 $f$ を定義し、そのような関数は合計で計算可能です。このセクションでは、それらがどれであるかを尋ねます。

## 証明された完全な機能

関数 $f : \mathbb{N}^k \to \mathbb{N}$ は、$k$ 引数を持つ閉じた項 $F : \mathrm{Nat} \to \dots \to \mathrm{Nat}$ がすべての引数に $F\,\overline{n_1} \cdots \overline{n_k} =_\beta \overline{f(n_1, \dots, n_k)}$ を持つ場合、システム F で *定義可能* になります。計算可能な関数は、そのプログラムがすべての入力で停止することが $\mathsf{PA}_2$ で証明できれば、$\mathsf{PA}_2$ で証明される可能性があります。

::: theorem thm:girsn-representable (Girard) {lean="none: the statement needs provable totality in second-order arithmetic, which is not defined in Lean"}
関数 $f : \mathbb{N}^k \to \mathbb{N}$ は、計算可能であり、$\mathsf{PA}_2$ で合計できる場合に限り、システム F で定義できます。
:::

定理は [@girard1972; @girard1989] の証明なしで述べられています。 @sec:girsn-consistencyが述べたように、一方向は、$\mathsf{PA}_2$のタイプ$\mathrm{Nat}$でシステムFの項の正規化を形式化し、各項に対して個別に機能します。もう 1 つは、@thm:girsn-unprovable の背後にあるシステム F の $\mathsf{PA}_2$ の解釈です。クラスは大人数です。これには、システム T のすべての項の正規化を対角化する関数は、$\mathsf{PA}_2$ では合計であることが証明されますが、$\mathsf{PA}$ では証明されないため、ペアノ算術で合計を証明するすべての関数が含まれています。

## アッカーマン・ピーター関数

1 つのタイプの数値を含む単純に型付けされた微積分は、拡張多項式 (@thm:stlc-schwichtenberg) のみを定義します。システム F は任意の型で反復し、$\mathrm{Nat} \to \mathrm{Nat}$ 型での反復は原始的な再帰を超えます。しましょう
$$ \mathrm{ack} = \lambda m{:}\mathrm{Nat}.\,m\,[\mathrm{Nat} \to \mathrm{Nat}]\,G\,\mathrm{succ}, \qquad G = \lambda f{:}\mathrm{Nat} \to \mathrm{Nat}.\lambda n{:}\mathrm{Nat}.\,n\,[\mathrm{Nat}]\,f\,(f\,\overline{1}). $$

::: proposition prop:girsn-ackermann (Ackermann-Péter in System F) {lean="none: only the typing and the equations are in reach; the bound on the number of reduction steps needs a cost model of reduction in System F"}
1. 用語 $\mathrm{ack}$ には、タイプ $\mathrm{Nat} \to \mathrm{Nat} \to \mathrm{Nat}$ と、アッカーマン・ペーター関数 @def:prec-ackermann の $A$ の $\mathrm{ack}\,\overline{m}\,\overline{n} =_\beta \overline{A(m, n)}$ があります。
2. $\mathrm{ack}\,\overline{m}\,\overline{m}$ の消去を通常の形式に縮小するステップ数は、$m$ の原始帰納関数によって制限されません。同じことが用語自体にも当てはまり、その削減には少なくとも消去と同じ数のステップがあります。
:::

::: proof
1. タイプはルールに従います。$f : \mathrm{Nat} \to \mathrm{Nat}$ の場合、$n\,[\mathrm{Nat}]\,f\,(f\,\overline{1})$ はタイプ $\mathrm{Nat}$ になるため、$G : (\mathrm{Nat} \to \mathrm{Nat}) \to \mathrm{Nat} \to \mathrm{Nat}$ になります。項 $h$ が、すべての $k$ に対して $h\,\overline{k} =_\beta \overline{g(k)}$ の場合、関数 $g : \mathbb{N} \to \mathbb{N}$ を表すとします。 $G$ の $m$ コピーを持つ $\mathrm{ack}\,\overline{m} =_\beta G^m\,\mathrm{succ}$ があり、$m$ の帰納法によって、$G^m\,\mathrm{succ}$ が $A(m, \cdot)$ を表すことを示します。 $m = 0$ の場合、$\mathrm{succ}$ は $n \mapsto n + 1$ (@prop:sysf-numerals) を表します。 $h$ は $g = A(m, \cdot)$ を表します。続いて$G\,h\,\overline{n} =_\beta \overline{n}\,[\mathrm{Nat}]\,h\,(h\,\overline{1}) =_\beta h^{n+1}\,\overline{1} =_\beta \overline{g^{n+1}(1)}$。 $n$、$A(m + 1, n) = g^{n+1}(1)$ の誘導により、$n = 0$ の場合、両側は $A(m, 1)$、$A(m + 1, n + 1) = g(A(m + 1, n)) = g(g^{n+1}(1))$ になります。したがって、$G\,h$ は $A(m + 1, \cdot)$ を表します。
2. 用語のサイズは、その変数、抽象化、およびアプリケーションの数です。サイズ項 $s$ 内のステップ $(\lambda x.P)\,Q \to_\beta P[x := Q]$ は、最大 $s^2$ のサイズ項を与えます。その理由は、$P$ 内の $x$ のコピー数は最大でも $P$ のサイズであり、各コピーは $Q$ のサイズの項に置き換えられるためです。したがって、サイズ $s_0$ の項からの $k$ ステップにより、最大 $s_0^{2^k}$ のサイズが得られます。消去された項 $\mathrm{ack}\,\overline{m}\,\overline{m}$ は、定数 $c$ のサイズ $s_0 \le c\,(m + 1)$ を持ち、その標準形式は数値 $A(m, m)$ であり、サイズは $A(m, m)$ より大きくなります。プリミティブ再帰 $p$ のステップ数が最大 $p(m)$ の場合は、プリミティブ再帰右側 $q(m)$ の $A(m, m) < (c\,(m + 1))^{2^{p(m)}}$ になります。 @thm:prec-ackermann-dominates には、すべての $m$ に対して $q(m) < A(m_0, m)$ を備えた $m_0$ があり、@prop:prec-ackermann-monotone によって $m \ge m_0$ に対して $A(m_0, m) \le A(m, m)$ があります。つまり、$m \ge m_0$ の $A(m, m) < A(m, m)$ ですが、これは誤りです。
:::

プログラムは、@sec:sysf-encodings のチェッカーの構文に $\mathrm{ack}$ を書き込みます。

```go file=examples/F7/girsn/ack.go region=girsn-ack
// Ack is the Ackermann function in System F. The step from row m to row
// m + 1 takes f to the function n ↦ f^(n+1)(1), by an iteration at Nat.
const Ack = "λm:Nat.m [Nat → Nat] (λf:Nat → Nat.λn:Nat.n [Nat] f (f 1)) succ"
```

`ExampleAckF` はそのタイプをチェックし、`AckF` は消去された用語 $\mathrm{ack}\,\overline{m}\,\overline{n}$ を通常の順序で正規化します。値は @def:prec-ackermann の再帰と一致し、ステップ数は値に応じて増加します。

```text
ack : Nat → Nat → Nat
A(m,n)/steps      n=0      n=1      n=2      n=3
m=0               1/6      2/6      3/6      4/6
m=1              2/10     3/13     4/16     5/19
m=2              3/17     5/33     7/55     9/83
m=3              5/37   13/191   29/881  61/3795
```

ゲーデルのシステム T では、より高次の型での同じ反復が可能であるため、アッカーマン・ペーター関数はシステム F をシステム T から分離しません。これらを分離するのは @thm:girsn-representable です。システム T はペアノ算術で合計が証明される関数を定義し、システム F は $\mathsf{PA}_2$ で合計が証明される関数を定義します。
