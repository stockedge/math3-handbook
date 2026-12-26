---
title: 演習
---

::: exercise exr:plf-is-formula {level=1}
次の文字列のうち数式はどれですか?式ごとに、構築順序を指定します。数式ではない各文字列について、@lem:plf-forms または @lem:plf-parenthesis-count を使用して理由を述べます。

1. $(p \wedge (q \vee r))$
2. $\neg (p) \to q$
3. $((p \to q))$
4. $(\neg p \leftrightarrow \neg \neg q)$
5. $(p \wedge q \wedge r)$
6. $\bot \bot$
:::

::: exercise exr:plf-trees {level=1}
各式の形成ツリーを描き、その主接続詞、その深さ、および部分式の数を与えます。

1. $((p \to q) \wedge (q \to p))$
2. $\neg \neg (p \vee \neg q)$
3. $(((p \wedge q) \wedge r) \vee \neg (p \to \bot))$
:::

::: exercise exr:plf-evaluate {level=1}
$v(p) = 1$、$v(q) = 0$、$v(r) = 1$とします。各式の $\overline{v}(\varphi)$ をノードごとに計算します。

1. $((p \to q) \vee (q \to r))$
2. $\neg (p \leftrightarrow (q \vee \neg r))$
3. $(((p \wedge q) \to r) \leftrightarrow (p \to (q \to r)))$
:::

::: exercise exr:plf-tautologies {level=1}
どの式がトートロジーであるかを真理値表で判断します。そうでないものごとに、値 0 の割り当てを与えます。

1. $p \to (q \to p)$
2. $((p \to q) \to p) \to p$
3. $(p \to q) \vee (q \to p)$
4. $(p \vee q) \to (p \wedge q)$
5. $\bot \to p$
6. $((p \to q) \wedge (q \to r)) \to (p \to r)$
:::

::: exercise exr:plf-smallest-set {level=2}
すべての $\sigma, \tau \in S$ と各バイナリ接続 $\circ$ に対して、各変数と $\bot$、$\neg \sigma \in S$ および $(\sigma \circ \tau) \in S$ が含まれる場合に、閉じた文字列のセット $S$ を呼び出します。

1. 数式の集合が閉じていること、およびそれが各閉集合の部分集合であることを証明します。したがって、それはすべての閉集合の交差になります。
2. 左括弧の数が二項接続詞の出現数と等しい文字列のセットが閉じていることを証明します。 $(p)$ と $((p \wedge q))$ は数式ではないと推測します。
:::

::: exercise exr:plf-recursion-parts {level=2}
ルールがパーツ自体を使用する可能性がある、この形式の @thm:plf-recursion-formulas を証明してください。 $a$ をそのままにし、$h_\neg$ と $h_\circ$ を、すべての式 $\psi$、$\chi$、およびすべての $x, y \in X$ に対する $h_\neg(\psi, x) \in X$ と $h_\circ(\psi, \chi, x, y) \in X$ のような関数とします。次に、$F(\alpha) = a(\alpha)$、$F(\neg \psi) = h_\neg(\psi, F(\psi))$、および $F((\psi \circ \chi)) = h_\circ(\psi, \chi, F(\psi), F(\chi))$ を含む $F$ が 1 つだけ存在します。 (ペア $(\varphi, x)$ の値を使用して定理を適用します。) $\operatorname{Sub}$ がそのような再帰によって定義されていることを確認します。
:::

::: exercise exr:plf-consequence-both {level=2}
$\Gamma$ と $\Delta$ を数式のセットとする。

1. $\Gamma$ が満たされない場合、$\Gamma \models \varphi$ と $\Gamma \models \neg \varphi$ が正確に一致することを証明します。
2. $\Gamma \subseteq \Delta$ と $\Gamma \models \varphi$ の場合、$\Delta \models \varphi$ であることを証明します。
3. $\Gamma \models \varphi$ と $\Gamma \cup \{\varphi\} \models \psi$ の場合、$\Gamma \models \psi$ であることを証明します。
4. $\Gamma \models \varphi$ と $\Gamma \models \psi$ のとき、$\Gamma \models \varphi \wedge \psi$ であることを証明してください。 $\Gamma \models \varphi \vee \psi$ は $\Gamma \models \varphi$ または $\Gamma \models \psi$ を意味しないことを例で示します。
:::

::: exercise exr:plf-depth {level=2}
$\varphi$ の長さを $\ell$、深さを $d$ とします。

1. $\ell \leq 2^{d+2} - 3$ を証明してください。
2. $d \leq \ell - 1$ を証明してください。
3. 各 $d$ について、パート 1 で等しい式を見つけ、パート 2 で等しい式を見つけます。
:::

::: exercise exr:plf-equivalences {level=2}
表または @sec:plf-substitution のような一連の置換によって等価性 1 から 3 を証明し、4 を反証します。

1. $p \leftrightarrow q \equiv (p \to q) \wedge (q \to p)$
2. $\neg (p \leftrightarrow q) \equiv p \leftrightarrow \neg q$
3. $(p \leftrightarrow q) \leftrightarrow r \equiv p \leftrightarrow (q \leftrightarrow r)$
4. $p \to (q \to r) \equiv (p \to q) \to r$
:::

::: exercise exr:plf-count-neg-and {level=2}
$N_k$ を、接続詞 $\neg$ および $\wedge$ を含む変数 $p$ および $q$ から構築された式の数とし、接続詞は全部で $k$ 回発生します。 $k \geq 1$ に対する $N_0 = 2$ と $N_k = N_{k-1} + \sum_{i=0}^{k-1} N_i N_{k-1-i}$ を証明し、$N_1, \dots, N_4$ を計算します。
:::

::: exercise exr:plf-readability-by-count {level=3}
$\varphi = (\psi \circ \chi)$を式とします。 $\varphi$ 内のバイナリ接続詞の出現の場合、そのカウントを $c(\tau)$ とします。ここで、$\tau$ は、その出現前の $\varphi$ の一部です。

1. メイン結合語 $\circ$ のカウントが 1 であり、$\varphi$ の他のバイナリ結合語のカウントが少なくとも 2 であることを証明します。
2. @cor:plf-no-prefix を使用せずに、再度 @thm:plf-unique-readability を推定します。
3. 左から右へ 1 回のパスで数式の主結合語を見つけるアルゴリズムを説明します。
:::

::: exercise exr:plf-replacement-direct {level=3}
@lem:plf-substitution-values を使わずに、$\chi$ の帰納法によって @prop:plf-replacement を直接証明します。次に、より強力な形式を証明します。$\Gamma \models \psi \leftrightarrow \psi'$ の場合は、$\Gamma \models \chi[\psi/p] \leftrightarrow \chi[\psi'/p]$ です。
:::

::: exercise exr:plf-polish {level=3}
各変数と $\bot$ に重み 1、$\neg$ に重み 0、各バイナリ結合に重み $-1$ を与えます。文字列の重みは、そのシンボルの重みの合計です。

1. 各式のポーランド語形式の重みが 1 であり、空ではない適切な初期セグメントの重みが最大 0 であることを証明します。
2. ポーランド語形式の適切な最初のセグメントがポーランド語形式ではないことを証明し、ポーランド語形式特有の可読性を推定します。
3. パート 1 の逆を証明します。これらの記号の空ではない各文字列は、重み 1 を持ち、空ではない適切な初期セグメントの重みが最大 0 であり、式のポーランド語形式です。
:::

::: exercise exr:plf-catalan {level=3}
$T_n$ を @prop:plf-catalan と同様にします。 $T_n$ によってカウントされる式には、ある順序で $n$ シンボル $\wedge$ および $n + 1$ シンボル $p$ のポーランド語形式が含まれます。

1. @exr:plf-polish を使用して、$T_n$ が空ではない適切な初期セグメントの重みが最大 0 である $n$ シンボル $\wedge$ および $n + 1$ シンボル $p$ の文字列の数であることを示します。
2. $n$ シンボル $\wedge$ および $n + 1$ シンボル $p$ の任意の文字列を取得します。 $2n + 1$ 回転の 1 つ (最後のパーツを前に移動) がパーツ 1 のプロパティを持っていることを証明します。
3. $T_n = \frac{1}{2n+1} \binom{2n+1}{n} = \frac{1}{n+1} \binom{2n}{n}$ だと推測してください。
:::

::: exercise exr:plf-iff-parity {level=3}
$\varphi$ を、変数 $\neg$ と $\leftrightarrow$ のみが出現する式とする。

1. $\varphi$ の帰納法により、各割り当て $v$、$\overline{v}(\varphi) \equiv c + \sum_p n_p v(p) \pmod 2$ について証明します。ここで、$n_p$ は $\varphi$ 内の変数 $p$ の出現数、$c$ は $\neg$ および $\leftrightarrow$ の出現数です。
2. $\varphi$ で各変数が偶数回出現し、$\neg$ が偶数回出現する場合、$\varphi$ はトートロジーであると推定します。
3. $((p \leftrightarrow q) \leftrightarrow (q \leftrightarrow p))$ はトートロジーですか? $(p \leftrightarrow (\neg p \leftrightarrow q))$ですか？
:::

::: exercise exr:plf-post {level=4 source=post1921}
エミール・ポストは *Principia Mathematica* の命題部分を研究しました。その式では $\neg$ と $\vee$ が使用され、$\varphi \to \psi$ は $\neg \varphi \vee \psi$ の略称です。定理は、5 つの公理から 2 つの規則によって導出される公式です。公理は次のとおりです。
$$ \begin{gathered} (p \vee p) \to p, \quad q \to (p \vee q), \quad (p \vee q) \to (q \vee p), \\ (p \vee (q \vee r)) \to (q \vee (p \vee r)), \quad (q \to r) \to ((p \vee q) \to (p \vee r)) . \end{gathered} $$
ルールは置換 ($\varphi$ から $\varphi[\psi/p]$ を導出) と法則 ($\varphi$ および $\varphi \to \psi$ から $\psi$ を導出) です。

1. 各公理がトートロジーであることを証明します。
2. 導出の長さに関する帰納法によって、各定理がトートロジーであることを証明します。
3. システムが一貫していることを推測します。定理中に $\varphi$ の式に $\varphi$ と $\neg \varphi$ の両方が含まれる式はありません。 $p$ が定理ではないことも示してください。
:::

::: exercise exr:plf-frege {level=4 source=frege1879}
Gottlob Frege の *Begriffsschrift* は 2 次元で数式を書きました。 「$B$なら$A$」は、横線に$A$、縦線で結ぶ下の線に$B$を描きます。線の下にある小さな垂直ストロークは、その後に続くものを無効にします。この本の命題公理は、私たちの表記では $a \to (b \to a)$ です。 $(c \to (b \to a)) \to ((c \to b) \to (c \to a))$; $(d \to (b \to a)) \to (b \to (d \to a))$; $(b \to a) \to (\neg a \to \neg b)$; $\neg \neg a \to a$;そして$a \to \neg \neg a$。

1. 6 つの公理がトートロジーであることを証明します。
2. フレーゲが描いた公式は、横に木が描かれています。彼の表記に括弧が必要ない理由を説明してください。
3. $\neg$、$\wedge$、$\vee$、$\to$、および $\leftrightarrow$ のすべての式が、$\neg$ と $\to$ の式と同等であるため、フレーゲの 2 つの接続詞は何も失われないことを示します。
:::

::: exercise exr:plf-compute-table {level=2 compute=true}
パッケージ example/F2/formula を使用するか、独自のリーダーを作成して、文字列として指定された数式の真理値表を出力します。

1. @exr:plf-tautologies の公式の表を印刷して、答えを確認してください。
2. $\varphi_n = ((\dots((p_1 \leftrightarrow p_2) \leftrightarrow p_3) \dots) \leftrightarrow p_n)$ にしましょう。 $n = 1, \dots, 12$ の値が 1 の行をカウントし、その数を @exr:plf-iff-parity で説明します。
3. $\varphi_n$ のテーブルの $n = 16, 18, 20, 22$ の時間を計測し、$n = 40$ の時間を推定します。
:::
