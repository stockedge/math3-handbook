---
title: エーレンフォイヒト・フライセ ゲーム
---

基本的等価性では、2 つの構造が同じ文を満たすかどうかが問われます。文章は無限にあるので、一つ一つ確認することはできません。このセクションでは、文を 2 人のプレーヤー間のゲームに置き換え、ゲームのラウンドごとに文の数量詞をカウントします。このセクションでは、言語 $\mathcal{L}$ には関係記号のみがあるため、その用語は変数になります。

## 数量子のランク

::: definition def:dfn-quantifier-rank (数量子のランク)
式 $\varphi$ の **量化子ランク** は、第 5 章のその量化子の深さ $\operatorname{qd}(\varphi)$ であり、ネストされた量化子の最大数です。 $\mathfrak{A}$ と $\mathfrak{B}$ が $n$ 以下の数量詞ランクの同じ文を満たす場合、$\mathfrak{A} \equiv_n \mathfrak{B}$ と書きます。
:::

したがって、各 $n$ の $\mathfrak{A} \equiv_n \mathfrak{B}$ のときは、正確に $\mathfrak{A} \equiv \mathfrak{B}$ になります。文 $\forall x \, \forall y \, (x < y \to \exists z \, (x < z \wedge z < y))$ のランクは $3$ です。文 $(\exists x \, P(x) \wedge \exists y \, \neg P(y))$ のランクは $1$ です。これは、量化子がネストされずに横に並んでいるからです。

::: lemma lem:dfn-finitely-many (各ランクの有限多数の公式)
$\mathcal{L}$ を有限かつリレーショナルとし、$k, n \geq 0$ とします。論理的等価性までは、$x_1, \dots, x_k$ 内で自由変数を持つ最大 $n$ のランクの式が有限個存在します。
:::

::: proof
$n$ の誘導により。 $n = 0$ の場合、$\mathcal{L}$ は有限であり、各項は変数であるため、$x_1, \dots, x_k$ には有限の数の原子式が存在します。そのうちの $m$ があるとしましょう。量化子のない式はそれらの命題的な組み合わせであり、その真理値は $m$ 原子の真理値にのみ依存します。したがって、@thm:bool-normal-form の引数により、等価になるまでのそのような式は最大でも $2^{2^m}$ 個あります。

$n + 1$ の場合、最大 $n + 1$ のランクの式は、原子式と、最大 $n$ のランクの $\psi$ を含む式 $\exists y \, \psi$ および $\forall y \, \psi$ の命題的組み合わせです。 @prop:fol-renamingまでに$y = x_{k + 1}$を取得する可能性があります。帰納法により、$x_1, \dots, x_{k + 1}$ には等価になるまでそのような $\psi$ が有限個存在するため、式 $\exists x_{k + 1} \, \psi$ と $\forall x_{k + 1} \, \psi$ も有限個存在します。それらの命題の組み合わせも、等価になるまでは有限に多くなります。
:::

## ゲーム

$\mathfrak{A}$ と $\mathfrak{B}$ を $\mathcal{L}$ 構造と $n \geq 0$ とします。 $n$ ラウンドのゲームには、*スポイラー* と *デュプリケーター* の 2 人のプレーヤーがいます。各ラウンドで、スポイラーは構造の 1 つとその要素を選択し、デュプリケーターはもう一方の構造の要素で応答します。 $n$ ラウンドの後、要素 $a_1, \dots, a_n \in A$ と $b_1, \dots, b_n \in B$ があり、$a_i$ と $b_i$ はラウンド $i$ で選択されました。スポイラーは構造間の違いを示そうとし、デュプリケーターはそれを隠そうとします。

有限集合 $\{a_1, \dots, a_k\} \subseteq A$ から $B$ への $p(a_i) = b_i$ への写像 $p$ は、2 つの条件が成立する場合、*部分同型* になります。まず、$a_i = a_j$ は、$b_i = b_j$ のときに正確に当てはまります。第二に、$\mathfrak{A} \models R[a_{i_1}, \dots, a_{i_r}]$ は、アリティ $r$ の各関係記号 $R$ とすべてのインデックスに対して、$\mathfrak{B} \models R[b_{i_1}, \dots, b_{i_r}]$ のときに正確に当てはまります。言い換えると、$a_1, \dots, a_k$ と $b_1, \dots, b_k$ は、$x_1, \dots, x_k$ で同じ原子式を満たします。

::: definition def:dfn-ef-game (エーレンフォイシュト・フライセ ゲーム)
$\mathfrak{A}$ と $\mathfrak{B}$ に対する $n$ ラウンドの **エーレンフォイヒト-フライセ ゲーム** では、最後に $a_i \mapsto b_i$ が部分同型である場合、Duplicator がプレイに勝ちます。 $a \in A^k$ および $b \in B^k$ の場合、次の場合、デュプリケーターは $(a, b)$ から *勝利します* $n$ *を使用して* $n$ *左に丸めます*

1. マップ $a_i \mapsto b_i$ は部分同型です。そして
2. $n > 0$ の場合、$a' \in A$ ごとに $b' \in B$ があり、$b' \in B$ ごとに $a' \in A$ があり、$n - 1$ ラウンドを残して Duplicator が $(a a', b b')$ から勝ちます。

ここで、$a a'$ は、$a$ の後に $a'$ が続くタプルです。 Duplicator が $n$ ラウンドが残っている空のポジションから勝つと、$n$ ラウンドの*ゲームに勝ち*、$\mathfrak{A} \sim_n \mathfrak{B}$ と書きます。
:::

2 番目の節では、Duplicator の勝利戦略とは何か、つまり、勝利した位置を維持するスポイラーの各動きに対する答えを示します。部分同型の制限は部分同型であるため、各ラウンドでの節 1 のチェックは、最後のチェック以外には何も追加しません。

::: theorem thm:dfn-ef (エーレンフォイヒト・フライセの定理)
$\mathfrak{A}$ および $\mathfrak{B}$ をリレーショナル言語、$a \in A^k$、$b \in B^k$、および $n \geq 0$ の構造体とします。

1. Duplicator が $n$ を左に丸めて $(a, b)$ から勝った場合、ランクが最大 $n$ の各式 $\varphi(x_1, \dots, x_k)$ が $\mathfrak{B} \models \varphi[b]$ の場合に限り、$\mathfrak{A} \models \varphi[a]$ になります。
2. $\mathcal{L}$ が有限の場合、その逆が成り立ちます。

特に、$\mathfrak{A} \sim_n \mathfrak{B}$ は $\mathfrak{A} \equiv_n \mathfrak{B}$ を意味し、有限リレーショナル言語では 2 つは同等です。
:::

::: proof
どちらの部分も $n$ の誘導によって行われます。 $n = 0$ の場合、ランク $0$ の式は原子式の命題組み合わせであり、部分同型の条件は、$a$ と $b$ が同じ原子式を満たすことを示します。

パート 1、$n + 1$ へのステップ。 Duplicator が $n + 1$ ラウンドを残して $(a, b)$ から勝ちます。 $a$ と $b$ が一致する式 $\varphi$ は、接続詞の下で閉じられています。したがって、節 1 で扱うアトミック式と、最大 $n$ のランクの $\psi$ を持つ式 $\exists y \, \psi$ および $\forall y \, \psi$ を扱うだけで十分です。 @prop:fol-renamingまでに$y = x_{k + 1}$を取得する可能性があります。 $\mathfrak{A} \models \exists x_{k + 1} \, \psi [a]$、証人$a'$にしましょう。スポイラーに $a'$ をプレイさせ、$b'$ を勝利の答えとします。帰納法では、$\mathfrak{B} \models \psi[b b']$、したがって、$\mathfrak{B} \models \exists x_{k + 1} \, \psi [b]$。 $\mathfrak{B}$から$\mathfrak{A}$への方向は構造を交換したものと同じであり、$\forall x_{k + 1} \, \psi$は$\neg \exists x_{k + 1} \, \neg \psi$と同等です。

パート 2、$n + 1$ へのステップ。 $a$ と $b$ が最大 $n + 1$ のランクの同じ式を満たすようにします。第1項はランク$0$の場合に成立します。スポイラーに$a' \in A$をプレイさせます。 @lem:dfn-finitely-many により、$x_1, \dots, x_{k + 1}$ 内で最大 $n$ のランクの有限数の式 $\varphi_1, \dots, \varphi_r$ を選択し、そのような各式がそのうちの 1 つと等価になるようにします。 $\theta$ を、$\varphi_i$ と $\mathfrak{A} \models \varphi_i[a a']$、および $\neg \varphi_i$ と $\mathfrak{A} \not\models \varphi_i[a a']$ の結合とします。そうすると、$\theta$ は最大で $n$ と $\mathfrak{A} \models \exists x_{k + 1} \, \theta [a]$ のランクになります。この式のランクは最大 $n + 1$ なので、$\mathfrak{B} \models \exists x_{k + 1} \, \theta [b]$、証人 $b'$ になります。次に、$a a'$ と $b b'$ は同じ $\varphi_i$ を満たすため、最大 $n$ で同じ順位の式を満たします。誘導により、Duplicator は $n$ ラウンドを残して $(a a', b b')$ から勝ちます。 $\mathfrak{B}$ のスポイラーの移動も同様に処理されます。
:::

パート 1 は有限性を必要としないため、無限の言語と無限の構造に適用されます。 2 つの構造が基本的に同等であることを示すには、各 $n$ に対する勝利戦略を Duplicator に与えるだけで十分です。

## 有限線形次数

$m \geq 1$ の場合、$L_m$ を線形次数 $(\{1, \dots, m\}, <)$ とします。次の結果は、大きな有限順序はランクの小さな文では区別できないことを示しています。

::: proposition prop:dfn-linear-orders-rank (大規模な有限注文は似ている)
$n \geq 0$ とし、$m, k \geq 2^n - 1$ とします。次に$L_m \equiv_n L_k$。
:::

::: proof
@thm:dfn-ef までに、Duplicator に $n$ ラウンドの勝利戦略を与えるだけで十分です。 $L_m$ に 2 つの追加ポイント $0$ と $m + 1$ を追加し、$L_k$ にポイント $0$ と $k + 1$ を追加し、これらを試合前に選択したものとして扱います。$0$ は $0$ に、$m + 1$ は $k + 1$ に一致します。 $d(u, v) = |u - v|$にしましょう。デュプリケーターは、パートナー $u', v'$ との $L_m$ または $L_m$ の選択された 2 つのポイント $i$ のラウンド後、次のプロパティを保持します。
$$
u < v \iff u' < v' 、 \qquad \text{and} \qquad d(u, v) = d(u', v') \ \text{、または両方が少なくとも } 2^{n - i} である。
$$
$1$ ラウンドの前は、$d(0, m + 1) = m + 1 \geq 2^n$ および $d(0, k + 1) \geq 2^n$ 以降、この値が保持されます。

ラウンド $i$ の後にプロパティを保持し、ラウンド $i + 1$ でスポイラーに $L_m$ の $x$ を選択させます。 $L_k$のケースは左右対称です。 $e = 2^{n - i - 1}$にしましょう。以前に $x$ が選択されていた場合、Duplicator はそのパートナーで応答します。それ以外の場合は、$u < x < v$ を、パートナー $u' < v'$ を持つ $x$ の各側で最も近い選択された点とする。

- $d(u, v) = d(u', v')$ の場合は、$x' = u' + (x - u)$ と答えます。
- それ以外の場合は、両方とも $2e$ 以上です。 $d(u, x) < e$の場合は$x' = u' + d(u, x)$と答えてください。 $d(x, v) < e$の場合は$x' = v' - d(x, v)$と答えてください。両方とも $e$ 以上の場合は、$x' = u' + e$ と答えます。

いずれの場合も $u' < x' < v'$ であり、$x'$ から $u'$ および $v'$ までの距離は、$x$ から $u$ および $v$ までの距離と一致するか、少なくとも $e$ です。たとえば、2 番目のケースでは $d(x', v') = d(u', v') - d(u, x) \geq 2e - e$ です。点 $x'$ は、$x$ の最も近い点のパートナーの間にあるため、選択されたすべての点に対して $x$ と同じ位置になります。選択したポイントの $w > v$ とパートナーの $w'$、$d(x, w) = d(x, v) + d(v, w)$、および $d(x', w') = d(x', v') + d(v', w')$。加数の各ペアでは、2 つのメンバーが等しいか、両方とも少なくとも $e$ であるため、合計は等しいか、両方とも少なくとも $e$ になります。 $u$以下の点も同様に扱います。したがって、このプロパティは $i + 1$ ラウンド後も保持されます。 $n$ ラウンド後のバウンドは $2^0 = 1$ です。少なくとも $1$ の距離にある 2 つの点が異なるため、選択された点はパートナーが同じである場合に正確に等しく、順序は維持されます。したがって、マップは部分同型写像です。
:::

バインドされた$2^n - 1$は鋭いです。 $m < 2^n - 1$ と $m \neq k$ の場合、スポイラーはギャップを半分にする (@exr:dfn-linear-orders-sharp) ことで、$L_m$ と $L_k$ での $n$ ラウンドのゲームに勝ちます。 @fig:dfn-ef-game は、$L_8$ と $L_9$ の 3 ラウンドのゲームを示します。

::: figure fig:dfn-ef-game {fig=f2-dfn-ef-game width=0.95}
$L_8$ (上) と $L_9$ (下) の 3 ラウンドのゲームで、Duplicator は @prop:dfn-linear-orders-rank の戦略をプレイします。終点 $0$ と $m + 1$ は中空で描画されます。ラウンド 1: スポイラーは $L_8$ で $4$ をプレイし、デュプリケーターは $4$ に回答します。ラウンド 2: スポイラーは両方の隣人から少なくとも $2$ の距離で $L_9$ で $7$ をプレイし、デュプリケーターは $4 + 2 = 6$ で答えます。ラウンド 3: スポイラーは $L_8$ で $5$ をプレイし、デュプリケーターは $5$ に回答します。一致したペアの順序は同じであるため、Duplicator が勝ちます。
:::

::: proposition prop:dfn-even-not-definable (均一性は一次ではありません)
$m$ が偶数である場合にのみ、各 $m \geq 1$、$L_m \models \sigma$ となるような $\{<\}$ の文 $\sigma$ はありません。
:::

::: proof
$\sigma$ のランクを $n$ とします。 @prop:dfn-linear-orders-rank により、$L_{2^n}$ と $L_{2^n + 1}$ は最高 $n$ のランクの同じ文を満たします。そのため、$\sigma$ は両方で真、またはどちらにも真ではありません。 2 つのサイズのうち 1 つは偶数で、もう 1 つは奇数です。
:::

コンパクト性はそれ自体では有限構造のクラスについて何も語らないので、これを証明することはできません。ゲームでは、各オーダーのペアに必要な正確なラウンド数が表示されます。

## 検索で勝負を決める

有限構造の場合、獲得位置の定義は再帰であり、プログラムはそれに従うことができます。 $n$ ではポジションの数が急速に増加しますが、多くのポジションは何度も満たされるため、プログラムは各回答をテーブルに保存します。

::: algorithm alg:dfn-ef-game (ゲームの勝者)
入力: 有限リレーショナル言語の有限構造 $\mathfrak{A}$ および $\mathfrak{B}$、タプル $a \in A^k$ および $b \in B^k$、および $n \geq 0$。出力: Duplicator が $n$ を左に丸めて $(a, b)$ から勝つかどうか。

1. $a_i \mapsto b_i$ が部分同型でない場合は、no を返します。
2. $n = 0$ の場合は、yes を返します
3. テーブルに $(a, b, n)$ の答えがある場合は、それを返します
4. 各 $a' \in A$: $b' \in B$ が「いいえ」の場合、$(a a', b b', n - 1)$ に対して「はい」が返され、格納して「いいえ」を返します。
5. 各 $b' \in B$: $a' \in A$ が「いいえ」の場合、$(a a', b b', n - 1)$ に対して「はい」が返され、格納して「いいえ」を返します。
6. 保管して返却します はい
:::

Examples/F2/efgame のメソッド `Duplicator` は、次のアルゴリズムを実行します。

```go file=examples/F2/efgame/efgame.go region=search
if !Partial(g.Lang, g.A, g.B, a, b) {
    return false
}
if n == 0 {
    return true
}
key := fmt.Sprint(a, b, n)
if w, ok := g.memo[key]; ok {
    return w
}
win := true
// Spoiler chooses x in A, and Duplicator needs an answer y in B; then the same with the sides exchanged.
for x := 0; x < g.A.N && win; x++ {
    win = slices.ContainsFunc(seq(g.B.N), func(y int) bool {
        return g.Duplicator(append(slices.Clone(a), x), append(slices.Clone(b), y), n-1)
    })
}
for y := 0; y < g.B.N && win; y++ {
    win = slices.ContainsFunc(seq(g.A.N), func(x int) bool {
        return g.Duplicator(append(slices.Clone(a), x), append(slices.Clone(b), y), n-1)
    })
}
g.memo[key] = win
return win
```

テストでは、$n \leq 3$ および $1 \leq m, k \leq 9$ の $L_m$ および $L_k$ でプログラムを実行します。彼らは @prop:dfn-linear-orders-rank を確認し、$m \neq k$ と $\min(m, k) < 2^n - 1$ のそれぞれのケースでスポイラーが勝つことを確認しているため、この範囲では境界が鋭いです。

::: check chk:dfn-ef-games
1. $\forall x \, (\exists y \, (x < y) \wedge \exists y \, \exists z \, (y < z \wedge z < x))$ の量化子のランクは何ですか?
2. $L_2$ と $L_3$ での $2$ ラウンドのゲームに勝つのは誰ですか?勝利戦略を説明します。
3. Duplicator が 2 つの線形注文で $1$ ラウンドのゲームに勝つことを示します。
:::
