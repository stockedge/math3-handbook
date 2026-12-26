---
title: 「モデルの等価性」
---

計算可能な関数の 3 つの定義が現在テーブルにあります: レジスタ プログラムによるもの (@def:rgm-computable)、チューリング マシンによるもの (@def:turm-computable)、および再帰項によるもの (@def:murec-partial-recursive)。それらは異なる方法で、異なるプリミティブを使用して作成されており、彼らは同意しています。

::: theorem thm:murec-equivalence (Equivalence of the models) {lean="none: the proof needs the normal form and the programs for the partial recursive functions, which this library has not stated yet"}
部分関数 $f \colon \mathbb{N}^k \rightharpoonup \mathbb{N}$ と $k \ge 1$ の場合、以下は同等です。

1. $f$ はレジスタ プログラムによって計算できます。
2. $f$ はチューリング計算可能です。
3. $f$ は部分帰納的です。

さらに、$f$ は、それが合計であり計算可能である場合、正確に合計帰納的です。
:::

::: proof
1と2は@thm:turm-equivalenceで同等です。 @thm:murec-recursive-computable では 3 が 1 を意味し、@thm:murec-normal-form では 1 が 3 を意味します。全体再帰関数は全体である部分再帰関数であるため、最後の文が続きます。
:::

@fig:murec-opening の各矢印はコンパイラです。同じ機能を使用して、あるモデルの記述を別のモデルの記述に変換します。第 2 章および @sec:murec-to-machines のコンパイラは、パッケージ `tm` および `mu` と同様に実行できるプログラムです。レジスタ プログラムから再帰項への矢印もコンパイラです。$U(\mu s \, [\, T_k(e, x, s) \,])$ という用語は $e$ から書き下され、$T_k$ と $U$ はすべてのプログラムに対して 1 回固定されます。

3 つのクラスが一致するため、この巻では同じ部分関数に対して *computable*、*partial recursive*、および *Turing computable* という単語を使用し、引数を最短にするモデルを選択します。全計算可能関数は全再帰関数と同じです。セットは、そのインジケーター関数が計算可能 (@def:rgm-decidable) の場合、*決定可能* です。これは、@def:murec-total-recursive の意味での *帰納的* と同じです。

## 文字列、整数、リスト

モデルは数値に基づいて計算し、第 1 章のコードはその計算を他の有限オブジェクトに渡します。文字列、整数、またはリストに対する関数は、コード上で誘導される関数が計算可能である場合に計算可能です。整数の場合、$n \ge 0$ には $\zeta(n) = 2n$、$n < 0$ には $\zeta(n) = -2n - 1$ というコードを使用します。これにより、$0, -1, 1, -2, 2, \dots$ が $0, 1, 2, 3, 4, \dots$ としてリストされます。自然数のリストには @thm:rgm-sequence-coding のコードがあり、$\{1, \dots, b\}$ を超える文字列には $\operatorname{str}_b$ または @prop:rgm-strings のコードがあります。

::: proposition prop:murec-strings (Computing on codes) {lean="none: the proof is long and is left to a later pass"}
コードの次の関数は基本的な帰納的です。

1. $\{1, \dots, b\}$ を超える文字列の場合: 最後の文字、最後の文字を除いた残り、最後に文字を追加、長さ、連結。
2. 文字列の 2 つのコード間での変更: $\operatorname{str}_b(w)$ から $\operatorname{code}(w)$、一連の文字としての $w$ のコード、およびその逆。
3. 整数の場合: コード $\zeta$ の符号、絶対値、加算、減算、乗算。
4. リストの場合: 長さ、$i$ 番目のエントリ、前にエントリを追加、連結、反転。
:::

::: proof
1. @prop:rgm-strings のパート 2 は、$\operatorname{last}(z) = \operatorname{rem}(z \mathbin{\dot -} 1, b) + 1$、$\operatorname{rest}(z) = \operatorname{quot}(z \mathbin{\dot -} \operatorname{last}(z), b)$、およびマップ $z \mapsto bz + c$ を提供します。これらはすべて、$z > 0$ に対して帰納的プリミティブであり、場合によっては $z = 0$ で $0$ に設定されます。 $\operatorname{rest}^{(n)}$ を $\operatorname{rest}$ に $n$ 回適用するとします。これは、$n$ の基本的な再帰です。 $z > 0$は$\operatorname{rest}(z) < z$なので長さは$|z| = \mu n \le z \, [\, \operatorname{rest}^{(n)}(z) = 0 \,]$となります。連結は$(u, v) \mapsto u \cdot b^{|v|} + v$です。
2. $\operatorname{str}_b$ から $\operatorname{code}$ へ: $S(z, 0) = 0$ と $S(z, n + 1) = \operatorname{cons}(\operatorname{last}(\operatorname{rest}^{(n)}(z)), S(z, n))$ にします。次に、$S(z, n)$ は、最後の $n$ 文字を順番に並べたコードであり、変更は $S(z, |z|)$ です。戻る: $V(w, 0) = 0$ と $V(w, n + 1) = b \, V(w, n) + \operatorname{entry}(w, n + 1)$ にします。 $V(w, \operatorname{lh}(w))$ は、$w$ の文字の $\operatorname{str}_b$ コードです。
3. コード $z$ の整数の符号は $z$ のパリティであり、その絶対値は $\operatorname{quot}(z + \operatorname{rem}(z, 2), 2)$ です。各演算は 2 つの符号のケースによる定義であり、絶対値では $+$、$\mathbin{\dot -}$、$\cdot$ が使用され、最後に $\zeta$ によるエンコードが行われます。たとえば、符号が反対の 2 つの整数の合計の絶対値は $|a - b|$、つまり $(a \mathbin{\dot -} b) + (b \mathbin{\dot -} a)$ になります。
4. 長さ、エントリ、および $\operatorname{cons}$ は、@prop:prec-coding によって基本的に帰納的です。リスト $u$ と $v$ の連結は、$C(u, v, \operatorname{lh}(u))$ と $C(u, v, 0) = v$ および $C(u, v, n + 1) = \operatorname{cons}(\operatorname{entry}(u, \operatorname{lh}(u) \mathbin{\dot -} n), C(u, v, n))$ であり、これにより、$u$ のエントリが最後から最初に向かって $v$ の前に配置されます。 $u$ の反転は、$R(u, 0) = 0$ と $R(u, n + 1) = \operatorname{cons}(\operatorname{entry}(u, n + 1), R(u, n))$ による $R(u, \operatorname{lh}(u))$ です。
:::

パート 2 は、コードの選択が重要ではない理由です。文字列の関数は、一方のコードで計算可能であるときと同じように、もう一方のコードでも計算可能です。これは、この 2 つの関数は、両側での基本的な帰納的変更によって異なるためです。同じ引数は、相互に計算可能な 2 つのコードに対して機能します。チューリング マシンは単語を直接計算します。コードの計算と同じ関数を文字列に対して提供します。これは、@thm:turm-equivalence と、単語をコードの単項数字に変換してから元に戻すチューリング マシンに続きます。このようなマシンは第 2 章の方法で構築できますが、このボリュームではこの事実は使用されていません。

::: check chk:murec-equivalence
1. $\zeta(-3)$、$\zeta(3)$、およびコード $8$ の整数を計算します。
2. $z = \operatorname{str}_2(121) = 9$ の場合、$|z|$、$S(z, 1)$、$S(z, 2)$、および $S(z, |z|)$ を文字シーケンスのコードとして計算します。
3. @fig:murec-opening のどの矢印は、アッカーマン・ペーター関数がチューリング計算可能であることを示していますか?
:::
