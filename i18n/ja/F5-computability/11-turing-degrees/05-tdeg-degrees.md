---
title: チューリング度
---

チューリング還元性は事前順序 (@prop:ahier-preorder) であるため、$\le_m$ と同様にセットを次数にグループ化します。

::: definition def:tdeg-turing-degree (チューリング学位)
セット $A$ の **チューリング次数**は $\deg(A) = \{ B : B \equiv_T A \}$ です。 $A \le_T B$の場合は$\deg(A) \le \deg(B)$、$A <_T B$の場合は$\deg(A) < \deg(B)$と書きます。 $\mathbf{0} = \deg(\emptyset)$ と $\mathbf{0}' = \deg(\emptyset')$ にしましょう。学位が c.e. を保持している場合、学位は *c.e.* になります。セット。
:::

::: lean def:tdeg-turing-degree
:::

太字の $\mathbf{a}, \mathbf{b}, \dots$ は度を表します。次数は明確に定義されており、m 度の場合と同様に半次数です。 $\mathbf{0}$ は決定可能な集合の集合であり、決定可能な集合はセットごとに $\le_T$ であるため、これは最小次数です。 $\mathbf{0}' = \deg(K)$ by @prop:ahier-empty-jump。結合 $\deg(A) \vee \deg(B) = \deg(A \oplus B)$ は最小上限 (@exr:tdeg-join-lub) です。ジャンプ $\deg(A)' = \deg(A')$ は @prop:ahier-jump-monotone によって、$\mathbf{a} < \mathbf{a}'$ は @thm:ahier-jump によって明確に定義されています。毎西同じ定理により、集合は $\le_1 \emptyset'$ となるため、すべての c.e.度は $\mathbf{0}$ から $\mathbf{0}'$ の範囲にあります。 @fig:tdeg-degrees はこれらの事実を描きます。

::: figure fig:tdeg-degrees {fig=f5-tdeg-degrees width=0.9}
チューリング度。最下位は $\mathbf{0}$。ジャンプは $\mathbf{0} < \mathbf{0}' < \mathbf{0}''$ のように 1 度ずつ上に移動します。影付きのひし形は、$\mathbf{0}'$ 以下の度数を保持します。度、破線のひし形は $\mathbf{0}'$ と $\mathbf{0}''$ の間の度を保持します。 @thm:tdeg-kleene-post の次数 $\mathbf{a}$ と $\mathbf{b}$ は比較することができず、$\mathbf{0}'$ より下であり、それらの結合 $\mathbf{a} \vee \mathbf{b}$ は両方の上にあります。
:::

::: proposition prop:tdeg-uncountable (Countable degrees, uncountably many) {lean="none: this library has no numbering of the functions computable in an oracle yet"}
各次数は可算セットであり、指定された次数の下には可算数の次数のみが存在します。度数は数え切れないほどあります。
:::

::: proof
$A$を修正。各 $B \le_T A$ にはいくつかの $e$ の $\chi_B = \varphi^A_e$ があり、各 $e$ には最大 1 セットの $B$ が与えられます。したがって、$\le_T A$ となるセットは可算的に多くのみであり、最初の 2 つの主張が証明されます。可算可能な次数のみが存在する場合、$\mathbb{N}$ のすべての部分集合の集合は、可算集合の可算和集合となり、したがって可算 (@prop:card-countable-union) になります。これは @thm:cantor-power-set と矛盾します。
:::

## 比類のない2つの学位

2 つの学位は比較可能ですか? Kleene と Post は、$\mathbf{0}'$ [@kleenepost1954] より下であっても、そうではないことを示しました。 @prop:ahier-use と同様に、$0$ と $1$ の有限文字列によって $A$ と $B$ を構築します。文字列 $\tau'$ は、$\tau$ が $\tau'$ の最初の部分である場合、$\tau$ を *拡張します。 $x$ 上のオラクル プログラム $e$ の実行が出力 $y$ で停止し、$\tau$ の長さ $|\tau|$ より下の数値 $z$ についてのみ質問する場合、$\varphi^\tau_e(x) = y$ と書き込みます。

::: theorem thm:tdeg-kleene-post (Kleene and Post) {lean="none: the proof is a finite extension construction, and it is long"}
$A, B \le_T \emptyset'$と$A \not\le_T B$および$B \not\le_T A$のセットがあります。したがって、$\deg(A)$ と $\deg(B)$ は、$\mathbf{0}'$ よりも比較にならない程度です。
:::

すべての $e$ について、$R_{2e}$: $\chi_A \ne \varphi^B_e$、および $R_{2e + 1}$: $\chi_B \ne \varphi^A_e$ の要件を満たしています。一緒に $A \not\le_T B$ と $B \not\le_T A$ と言います。

::: algorithm alg:tdeg-kleene-post (有限拡張)
入力: オラクル $\emptyset'$。先頭では、$\sigma$ と $\tau$ は空の文字列です。

1. ステップ $2e$ では、$x = |\sigma|$ とします。 $\tau$ を拡張する $\tau'$ に $\varphi^{\tau'}_e(x)$ が定義されているかどうかを $\emptyset'$ に問い合わせます。
2. 「はい」の場合、コードの昇順で $(\tau', t)$ ペアを検索します。 $\tau'$ が $\tau$ を拡張し、$\varphi^{\tau'}_e(x)$ が $t$ ステップ内で停止するような最初のペアを取得し、$y$ をその出力とします。 $\tau$ を $\tau'$ に置き換え、$y = 0$ の場合はビット $1$、$y \ne 0$ の場合はビット $0$ を $\sigma$ に追加します。 「いいえ」の場合は、$0$ を $\sigma$ に追加します。
3. ステップ $2e + 1$ で、$\sigma$ と $\tau$ を交換して同様の操作を行います。
4. $A$ は、あるステップの $z$ と $\sigma(z) = 1$ のセットであり、$B$ は $\tau$ と同じです。
:::

::: proof (@thm:tdeg-kleene-post の証明)
ステップ 1 の質問の形式は $\exists \tau' \, \exists t \, D(\tau', t, e, x, \tau)$ で、$D$ は、$\tau'$ が $\tau$ を拡張し、$\tau'$ の回答を含む $x$ での $e$ の実行が $t$ ステップ内で停止することを示しています。 $D$ は @prop:ahier-use によって決定可能です。バイナリ文字列 $\tau$ は、2 進数が $1\tau$ である数値でコード化され、ペアリング関数 (@alg:rgm-pair) によってトリプル $(e, x, \tau)$ がコード化されます。したがって、これらの質問のセットは c.e. であり、@thm:ahier-jump による $\le_1 \emptyset'$ です。答えが「はい」の場合、$(\tau', t)$ ペアのコードによるステップ 2 の検索は終了します。各ステップで独自の文字列に 1 ビットが追加されるため、両方の文字列が際限なく増加し、$A$ と $B$ が定義されます。オラクル $\emptyset'$ で $z \in A$ を決定するには、$|\sigma| > z$ までの手順を実行します。したがって、$A \le_T \emptyset'$、$B \le_T \emptyset'$も同様です。

ステップ $2e$ を検討してください。答えが「はい」の場合、後の手順は $\tau'$ を拡張するだけなので、$\tau'$ は $\chi_B$ の最初の部分です。したがって、@prop:ahier-use では $\varphi^B_e(x) = y$、ビットの選択では $\chi_A(x) \ne y$ になります。答えが「いいえ」の場合は、$\varphi^B_e(x)$ が定義されているとします。その実行では有限の多くの質問が行われるため、それらを超えて $|\tau|$ を超えるある程度の長さの $B$ の最初の部分は、$\varphi^{\tau'}_e(x)$ が定義された $\tau$ を拡張した文字列 $\tau'$ になります。これは答えと矛盾します。したがって、$\varphi^B_e(x)$ は未定義であり、再び $\chi_A \ne \varphi^B_e$ になります。ステップ $2e + 1$ も同様です。
:::

Go 関数 `KleenePost` は、最大 $200$ ステップの実行を検索することで、$\emptyset'$ への質問を置き換えます。新しい質問ごとに最初に答え「いいえ」を試し、最短の実行を見つけます。

```go file=examples/F5/priority/priority.go region=extend
out, ext, ok := Extend(opp[i/2], str[other], x, limit)
bit := 0 // no run halts: φ(x) is undefined on every extension
if ok {
    str[other] = ext // keep the run of φ(x) on every later extension
    if out == 0 {
        bit = 1 // so that χ(x) = 1 ≠ 0 = φ(x)
    }
}
str[own] = append(str[own], bit)
```

実行では、`Opponents` の 4 つのオラクル プログラムを $\varphi_0, \dots, \varphi_3$ に置き換えます。 `Wait` は、オラクルが「はい」と答えるまで $x, x + 1, \dots$ について質問し、出力 $0$ で停止します。 `Zero`は$0$出力で即停止します。第 10 章の `NextIn` はオラクルで最小の $y \ge x$ を出力し、`Loop` は停止しません。 @fig:tdeg-finite-extension は 8 つのステップを示します。ステップ $0$ で、$0$ 上の `Wait` は $\tau = 1$ で一旦停止し、出力 $0$ になるため、$\sigma = 1$ になります。ステップ $4$ では、$3$ 上の `NextIn` が $\tau = 1111$ の後に出力 $3$ で停止するため、$\sigma$ はビット $0$ を取得します。 `Loop`には停止運転がありません。最後の文字列は $\sigma = 111010$ と $\tau = 111100$ です。

::: figure fig:tdeg-finite-extension {fig=f5-tdeg-finite-extension width=1.0}
`Opponents` に対する `KleenePost` の各ステップ後の文字列 $\sigma$ ($A$ の場合) および $\tau$ ($B$ の場合)。独自の文字列の新しいビットはボックスで囲まれ、$\varphi(x)$ の実行によって他の文字列内で修正されるビットは網掛けで表示されます。最後の列には実行の出力が表示されます。実行が停止していない場合はダッシュが表示されます。
:::

::: check chk:tdeg-degrees
1. $\deg(K) = \deg(\overline{K})$ですか？ $\deg_m(K) = \deg_m(\overline{K})$ですか？
2. @alg:tdeg-kleene-post のステップ 2 で、常に $1 - y$ を追加しないのはなぜですか?
3. @thm:tdeg-kleene-post のセット $A$ と $B$ は c.e.ですか?
:::
