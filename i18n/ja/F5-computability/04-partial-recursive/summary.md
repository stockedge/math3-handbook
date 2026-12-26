---
title: 概要
---

- 最小化 $\mu y \, [\, f(x, y) = 0 \,]$ は、以前のすべての値が定義されている場合、$f(x, y) = 0$ を伴う最小の $y$ です。そのような $y$ が存在せず、検索で最初に未定義の値が見つかった場合 (@def:murec-minimization、@fig:murec-search) は未定義です。未定義の値をスキップした検索により、停止問題が決定されます。
- 部分再帰関数は、@prop:murec-composition-partial (@def:murec-partial-recursive) のドメインを使用して、合成、原始帰納、最小化によって初期関数から構築されます。合計のものは合計再帰関数であり、Ackermann-Péter 関数 (@def:murec-total-recursive) が含まれるため、原始帰納関数よりも大きいクラスです。増加関数の逆関数と反例の検索は例です (@prop:murec-inverse、@eq:murec-goldbach)。呼び出しのバジェットを持つエバリュエーターは、値または「これまでのところ未定義」を返しますが、バジェットによって 2 つが区別されることはありません (@alg:murec-eval)。
- コンパイラは各項をレジスタ プログラムに変換します。合成は呼び出しに、再帰はカウントされたループに、最小化は $0$ (@alg:murec-compile、@thm:murec-recursive-computable、@fig:murec-compile) をテストするループに変換します。プログラムは正確で長いです。
- レジスタ プログラムの構成と実行は、番号 (@eq:murec-config-code、@fig:murec-coding) でコード化されます。ステップは原始帰納的 (@lem:murec-set、@thm:murec-step-primitive) であり、出力関数 $U$ (@def:murec-t-predicate、@alg:murec-t-predicate、@fig:murec-t-predicate) を備えた Kleene の述語 $T_k(e, x, s)$、「$s$ は $x$ 上の $P_e$ の実行の停止です」も同様です。
- クLeanの標準形式: $\varphi^{(k)}_e(x) \simeq U(\mu s \, [\, T_k(e, x, s) \,])$ であるため、すべての計算可能な関数は部分帰納的であり、1 回の検索で十分です (@thm:murec-normal-form、@fig:murec-normal-form、@prop:murec-one-mu)。
- レジスタ マシン、チューリング マシン、および部分再帰関数は、同じ部分関数 (@thm:murec-equivalence、@fig:murec-opening) を計算します。コードは結果を文字列、整数、リストに渡します (@prop:murec-strings)。
- Church-Turing の論文では、これらはアルゴリズムが計算する関数であると述べています (@def:murec-church-turing)。それはモデルの一致、チューリングの分析、ガンディの原理 (@fig:murec-thesis、@fig:murec-gandy) に基づいています。物理学や速度については何も述べておらず、本書ではそれを誰かがプログラムを書けるという約束として使用しています。
- Mathlib にも同じ理論があります。`Nat.rfind`、`Nat.Partrec`、コード `Nat.Partrec.Code` と `eval`、および予算 `evaln` を持つ評価器 (原始帰納 (@fig:murec-code-tree)) です。

|記号 |意味 |セクション |
| --- | --- | --- |
| $\mu y \, [\, f(x, y) = 0 \,]$ | $z < y$ ごとに $f(x, y) = 0$ と $f(x, z)$ が定義されている最小の $y$、何もない場合は未定義 | @sec:murec-minimization |
| $\operatorname{Mu}(f)$ | $f$ の最小化を表す用語 | |
| $\ulcorner c \urcorner$ |登録プログラムの構成 $c$ のコード | |
| $\operatorname{set}(z, i, a)$ |コード $z$ の $i$ 番目のエントリが $a$ に置き換えられます。 |
| $\operatorname{rep}(v, n)$ | $v$ の $n$ コピーのコード | |
| $\operatorname{init}_k(e, x)$ | $x$ でのプログラム $e$ の実行の最初の構成のコード | |
| $\operatorname{step}(e, c)$ |コード $c$ の後の構成のコード | |
| $\operatorname{Halt}(e, c)$ |コード $c$ の構成は停止しています。 |
| $T_k(e, x, s)$ |クLeanの T 述語: $s$ は、$k$ 引数に対するプログラム $e$ の実行の停止をコード化します。 @sec:murec-from-machines |
| $U(s)$ |出力関数、$s$ でコーディングされた最後の構成の $R_0$ の内容。 |
| $\zeta(n)$ |整数のコード $n$、$n \ge 0$ の場合は $2n$、$n < 0$ の場合は $-2n - 1$ | @sec:murec-equivalence |
