---
title: コーディング
---

レジスタには 1 つの自然数が保持されます。アルゴリズムはペア、リスト、文字列、数式に対して機能します。このセクションでは、プログラムがコードを構築してその部分を読み取ることができるように、これらすべてを 1 つの数字でコード化します。その後、リストまたは文字列の関数は、コードの一致関数が計算可能である場合に計算可能になり、ボリュームは数値のみで機能します。

## ペア

F1はペアリングで$\mathbb{N}^2$をカウントしました
$$ \pi(m, n) = T(m + n) + n, \qquad T(d) = \frac{d(d + 1)}{2}, $$ {#eq:rgm-ペアリング}
そして、$\pi \colon \mathbb{N}^2 \to \mathbb{N}$ が全単射 (@prop:card-pairing) であることを証明しました。 $m + n = d$ のペアは、グリッドの $d$ 番目の対角線を形成します。 $T(d)$ から $T(d) + d = T(d + 1) - 1$ までの $d + 1$ 番号を $(d, 0), (d - 1, 1), \dots, (0, d)$ の順序で取得します。したがって、番号順のペアは @fig:rgm-pairing のウォークを形成します。$(m, n)$ から、次のペアは
$$ \operatorname{next}(m, n) = \begin{cases} (m - 1, n + 1) & \text{if } m > 0, \\ (n + 1, 0) & \text{if } m = 0, \end{cases} $$
そして$\pi(\operatorname{next}(m, n)) = \pi(m, n) + 1$。たとえば、$\pi(2, 1) = T(3) + 1 = 7$ や $\pi(3, 5) = T(8) + 5 = 41$ などです。

逆関数には 2 つのコンポーネント、関数 $\pi_1$ および $\pi_2$ と、すべての $z$ に対する $z = \pi(\pi_1(z), \pi_2(z))$ があります。それらを計算するには、$z$ の対角線 $d$、$T(d) \le z$ を持つ最大の $d$ を見つけます。次に$n = z - T(d)$と$m = d - n$。

::: algorithm alg:rgm-pair (ペアリングとペアリング解除)
1. ペア: $m, n$ を入力します。 $T(m + n) + n$を返す
2. ペアリングを解除: $z$ を入力します。 $d \leftarrow 0$;一方、$T(d + 1) \le z$、$d \leftarrow d + 1$
3. $n \leftarrow z - T(d)$、$m \leftarrow d - n$; $(m, n)$を返す
:::

```go file=examples/F5/regm/code.go region=unpair
d := 0
for T(d+1) <= z {
    d++
}
n = z - T(d)
return d - n, n
```

::: figure fig:rgm-pairing {fig=f5-rgm-pairing width=1.0}
左: 点 $(m, n)$ には番号 $\pi(m, n) = T(m + n) + n$ が付いています。ウォークは $(d, 0)$ から $(0, d)$ まで各対角線 $m + n = d$ を上っていき、その後 $(d + 1, 0)$ にジャンプします。ウォークの $z$ 番目のポイントは、番号 $z$ のペアです。右: プログラム UnpairFst は、$R_0$ と $R_2$ のポイントを保持し、$R_1$ のユニットごとに 1 つずつ、$z$ 歩ずつ歩きます。
:::

::: theorem thm:rgm-pairing-computable (The pairing is computable) {lean="none: the proof needs programs for multiplication and division, which this library has not stated yet"}
$\pi \colon \mathbb{N}^2 \to \mathbb{N}$ とそのコンポーネント $\pi_1, \pi_2 \colon \mathbb{N} \to \mathbb{N}$ のペアは計算可能な関数です。
:::

::: proof
$\pi$ の場合、マクロ プログラム
$$ \begin{array}{ll} 1 & \mathrm{copy}(2, 0) \\ 2 & R_3 \leftarrow \mathrm{Add}(R_1, R_2) \\ 3 & R_0 \leftarrow \mathrm{Add}(R_0, R_3) \\ 4 & \mathrm{dec}(3, 6) \\ 5 & \mathrm{goto}\ 3 \\ 6 & \mathrm{halt} \end{array} $$
$n$ を $R_0$ に、$d = m + n$ を $R_3$ に置きます。 3行目から5行目は、$R_0$に$d$、$d - 1$、...、$1$を追加し、$R_3$が$0$になったところで停止します。したがって、$R_0$ は $n + T(d) = \pi(m, n)$ で終了します。 @prop:rgm-macroにより、$\pi$が計算可能です。

$\pi_1$ の場合、@fig:rgm-pairing のプログラム UnpairFst は、番号 $0$ のペアである $(R_0, R_2) = (0, 0)$ から開始され、$R_1$ のユニットごとに 1 ステップずつ進みます。
$$ \begin{array}{llcll} 1 & \mathrm{dec}(1, 9) & \quad & 6 & \mathrm{dec}(2, 1) \\ 2 & \mathrm{dec}(0, 5) & & 7 & \mathrm{inc}(0) \\ 3 & \mathrm{inc}(2) & & 8 & \mathrm{dec}(3, 6) \\ 4 & \mathrm{dec}(3, 1) & & 9 & \mathrm{halt} \\ 5 & \mathrm{inc}(2) & & & \end{array} $$
$R_0 > 0$ の場合、命令 2 ～ 4 は $(m, n)$ から $(m - 1, n + 1)$ に進みます。 $R_0 = 0$ の場合、命令 2 は 5 にジャンプし、命令 5 ～ 8 は $1$ を $R_2$ に追加し、次に $R_2$ を $R_0$ に移動します。これにより、$(0, n)$ から $(n + 1, 0)$ になります。歩行の $z$ ステップの後、ペアは、$\pi(\operatorname{next}(m, n)) = \pi(m, n) + 1$ と帰納法により、番号 $z$、および $R_1 = 0$ のペアになります。したがって、実行は $R_0$ の $\pi_1(z)$ および $R_2$ の $\pi_2(z)$ で停止します。プログラム UnpairSnd は $\mathrm{clear}(0)$ と $R_2$ の $R_0$ への移動で終了し、$\pi_2$ を計算します。
:::

$\pi$ のマクロ プログラムの展開には $96$ 命令が含まれており、入力 $3, 4$ では、$4389$ が $\pi(3, 4) = 32$ でステップ実行された後に停止します。 $7 = \pi(2, 1)$ 以降、$7$ の UnpairFst は、$47$ が $2$ とステップした後に停止し、UnpairSnd は、$56$ が $1$ とステップした後に停止します。

Mathlib には、`Nat.pair` という異なるペアがあり、`Nat.pair 3 5 = 28` が $\pi(3, 5) = 41$ になります。プログラムが計算するすべての全単射 $\mathbb{N}^2 \to \mathbb{N}$ は、プログラムが計算する逆関数も同様に機能します。この章のLean演習では Mathlib を使用します。

## 有限数列

F2 は、$i$ 番目の素数 (@def:inc-godel-number) である $p_i$ を使用して、シーケンス $(a_1, \dots, a_k)$ を番号 $p_1^{a_1 + 1} \cdots p_k^{a_k + 1}$ でコード化しました。そのコードは単射的ですが、ほとんどの数値は順序のないコードです。$0$ から $200$ までの数値のうち、$27$ だけが順序を持ちません。この章ではシーケンスをペアリングによってコード化し、すべての数値が正確に 1 つのシーケンスのコードになります。

::: theorem thm:rgm-sequence-coding (Sequence coding) {lean="none: the proof needs the computable pairing, which this library has not stated yet"}
自然数の有限シーケンスのコードを次のように定義します。
$$ \operatorname{code}() = 0, \qquad \operatorname{code}(a_1, a_2, \dots, a_k) = 1 + \pi(a_1, \operatorname{code}(a_2, \dots, a_k)) \quad (k \ge 1). $$
1. マップ $\operatorname{code}$ は、自然数の有限シーケンスのセットから $\mathbb{N}$ への全単射です。
2. 各 $k$ に対して、関数 $(a_1, \dots, a_k) \mapsto \operatorname{code}(a_1, \dots, a_k)$ が計算可能です。
3. コード $z$ を持つシーケンスの長さ $\operatorname{lh}(z)$ は、$z$ の計算可能な関数であり、その $i$ 番目のエントリ $\operatorname{entry}(z, i)$ も同様であり、$i = 0$ または $i > \operatorname{lh}(z)$ の場合は $0$ と見なされます。
:::

::: proof
1. $z$ に対する強い帰納法によって、$z$ が正確に 1 つのシーケンスのコードであることを示します。他のすべてのコードは少なくとも $1$ であるため、空のシーケンスはコード $0$ を持つ唯一のものです。 $z \ge 1$ とし、$\pi(h, w) = z - 1$ との唯一のペアである $(h, w) = (\pi_1(z - 1), \pi_2(z - 1))$ とします。シーケンス $(a_1, \dots, a_k)$ は、$k \ge 1$、$a_1 = h$、および $\operatorname{code}(a_2, \dots, a_k) = w$ のとき、コード $z$ を持ちます。 $w \le \pi(h, w) = z - 1 < z$ 以降、帰納法によりコード $w$ を持つシーケンスが 1 つだけ与えられ、コード $z$ を持つシーケンスが 1 つだけ与えられます。
2. 固定 $k$ の場合、コードは $k$ ネストされたペアになり、それぞれの後に $\mathrm{inc}$ が続きます。マクロ プログラムは、$\pi$ または @thm:rgm-pairing-computable のプログラムを呼び出して計算し、@prop:rgm-macro が適用されます。
3. 長さは、$0$ に到達する前に、$z$ から $\pi_2(z - 1)$ まで通過できる頻度をカウントします。マクロプログラム
$$ 1\ \mathrm{dec}(1, 5),\quad 2\ \mathrm{inc}(0),\quad 3\ R_1 \leftarrow \mathrm{UnpairSnd}(R_1),\quad 4\ \mathrm{goto}\ 1,\quad 5\ \mathrm{halt} $$
$R_0$ をカウンターとして使用してこれを実行し、$\pi_2(z - 1) < z$ 以降停止します。エントリの場合、$R_1$ の $z$ と $R_2$ の $i$ を含むマクロ プログラムは、$R_1$ から $1$ を減算します。 $i > 1$ の間、$R_1$ を $\pi_2(R_1)$ に置き換え、そこから $1$ を減算し、$R_2$ から減算します。次に、$\pi_1(R_1)$ を $R_0$ に置きます。 $R_1$ が $i$ よりも先に $0$ に達するか、または $i = 0$ に達すると、$0$ で停止します。パッケージのプログラムEntryMacroがこのプログラムです。
:::

@fig:rgm-prime-powers は、シーケンス $(1, 0, 2)$ の 2 つのコードを比較します。反復ペアリングは最後から順に機能します: $1 + \pi(2, 0) = 4$、次に $1 + \pi(0, 4) = 15$、次に $1 + \pi(1, 15) = 152$。

::: figure fig:rgm-prime-powers {fig=f5-rgm-prime-powers width=1.0}
シーケンス $(1, 0, 2)$ の 2 つのコード。上: 素数累乗による F2 のコード、$2^{1 + 1} \cdot 3^{0 + 1} \cdot 5^{2 + 1} = 1500$。下: この章のコード。最後から $4$、$15$、$152$ とペアリングを繰り返します。すべての数字はペアによる正確に 1 つのシーケンスのコードですが、$0$ から $200$ までの数字のうち $27$ だけが素数のべき乗によるコードです。
:::

## 文字列

アルファベット $\{ 1, 2, \dots, b \}$ を超える文字列は有限の文字列であるため、@thm:rgm-sequence-coding によるコードになります。短いコードでは、文字列をベース $b$ の数値として書き込み、$0, \dots, b - 1$ の代わりに数字 $1, \dots, b$ を使用します。これは *全単射ベース $b$* です:
$$ \operatorname{str}_b(c_1 c_2 \cdots c_k) = c_1 b^{k - 1} + c_2 b^{k - 2} + \dots + c_k, $$
空の文字列のコードは $0$ です。たとえば、$\operatorname{str}_2(121) = 4 + 4 + 1 = 9$ や $\operatorname{str}_3(31) = 9 + 1 = 10$ などです。通常の基本 $b$ と同様に、数字 $0$ を許可すると、文字列 $1$ と $01$ は同じコードになります。これがないと、コードは全単射になります。

::: proposition prop:rgm-strings (数値としての文字列)
$b \ge 1$ にしましょう。
1. マップ $\operatorname{str}_b$ は、$\{ 1, \dots, b \}$ 上の文字列から $\mathbb{N}$ への全単射です。
2. コード $z > 0$ の文字列の最後の文字は $c = ((z - 1) \bmod b) + 1$ で、文字列の残りのコードは $(z - c)/b$ です。最後に文字 $c$ を追加すると、コード $z$ が $bz + c$ にマップされます。
3. $z$ のこれらの関数、文字列の長さ、および 2 つの文字列を連結したコードは、コードの計算可能な関数です。
:::

::: proof
1 および 2。 $z > 0$ の場合、コード $z$ の文字列の最後の文字 $c$ は、$c \equiv z \pmod b$ および $1 \le c \le b$ を満たし、$c = ((z - 1) \bmod b) + 1$ のみが満たします。残りのコードは $(z - c)/b < z$ です。 @thm:rgm-sequence-coding と同様に、$z$ に対する強力な帰納法では、各コードに 1 つの文字列が正確に与えられます。最後に $c$ を追加すると、前の桁の値に $b$ が乗算され、$c$ が加算されます。
3. パート 2 の関数は、@prop:rgm-div とそれ以前のプログラムで計算可能な $\bmod$、除算、減算、乗算、加算を使用し、@prop:rgm-macro がそれらを合成します。長さは、$0$ に到達する前に最後の文字をどれだけ削除できるかをカウントします。 $u$ と $v$ の連結には、コード $\operatorname{str}_b(u) \cdot b^{|v|} + \operatorname{str}_b(v)$、積、べき乗、和が含まれます。
:::

::: lean prop:rgm-strings
:::

したがって、文字列から文字列への関数は、コード上で一致する関数が計算可能であれば、定義上計算可能です。パート 3 によると、コードの選択は重要ではありません。そのような 2 つのコード間の変更自体は計算可能です。 $b = 1$ の場合、文字列のコードはその長さであり、文字列 $1^x$ は、第 2 章のチューリング マシンの入力である $x$ の単項数値です。

::: check chk:rgm-coding
1. $\pi(4, 0)$、$\pi(0, 4)$、および番号 $20$ のペアを計算します。
2. どのシーケンスのコードが $3$ で、どのシーケンスのコードが $5$ ですか?
3. 文字列 $1$、$2$、$11$、$12$、$21$、$22$、$111$ の $\operatorname{str}_2$ を書き込みます。 $\{ 1, 2 \}$ 上のどの文字列にコード $13$ が含まれていますか?
:::
