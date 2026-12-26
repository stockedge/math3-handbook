---
title: 演習
---

::: exercise exr:halt-index-short {level=1}
プログラム $\mathrm{dec}(1, 3), \mathrm{inc}(0)$ の番号と、それが計算する 1 つの引数の関数を見つけます。次に、プログラム $P_{100}$ とその機能を見つけます。
:::

::: exercise exr:halt-first-partial {level=1}
@fig:halt-numbering を使用して、$\varphi_e$ が各 $e < 20$ の合計であることを示します。 $W_e \ne \mathbb{N}$ と $e$ が最も少ないのはどれですか?
:::

::: exercise exr:halt-universal-loop {level=2}
$P_{22} = \mathrm{dec}(0, 1)$ 上の @alg:halt-universal のインタープリタと入力 $0$ に従います。そのトレースの最初の 3 行を $(\ell, c, G)$ として、なぜ停止しないのかを述べてください。
:::

::: exercise exr:halt-zero-input {level=2}
$\{ e : \varphi_e(0) \downarrow \}$ が決定不可能であることを証明します。 s-m-n 定理を使用して、$e$ から、その入力を無視して $e$ 上で $P_e$ を実行するプログラムを構築します。
:::

::: exercise exr:halt-total-set {level=2}
@sec:halt-smn の関数 $g(a) = s^1_1(e, a)$ を使用して、$\{ e : \varphi_e \text{ total} \}$ が決定不可能であることを証明します。
:::

::: exercise exr:halt-k-range {level=2}
$K$ が計算可能な関数の合計の範囲であることを示します。 @alg:halt-dovetail と $K$ が無限であるという事実を使用します。
:::

::: exercise exr:halt-s-blank {level=3}
1. $S$ が計算可能であれば、@def:turm-busy-beaver の形式のチューリング マシンがブランク テープ上で停止するかどうかを決定できることを示します。
2. この問題が決定不可能であることを示します。$e$ から、@thm:turm-equivalence と @thm:halt-smn を使用して、$P_e$ が $e$ で停止するときに正確にブランク テープで停止するチューリング マシンを構築します。
:::

::: exercise exr:halt-two-values {level=3}
$\varphi_e(e) = 0$ の場合は $\psi(e) = 1$ とし、$0$ ではなく $\varphi_e(e)$ が定義されている場合は $\psi(e) = 0$ とし、それ以外の場合は $\psi(e)$ を未定義とします。 $\psi$ は部分的に計算可能であり、全体的な計算可能な拡張がないことを証明します。したがって、$\{ 0, 1 \}$ に値を持つ関数であっても、値を持たない可能性があります。
:::

::: exercise exr:halt-smn-length {level=3}
固定 $e$、$m$、$n$ の $a$ と $s^m_n(e, a) > e$ の $s^m_n(e, a)$ が単射であることを示します。すべての計算可能な関数には無限に多くのインデックスがあると再び結論付けます。
:::

::: exercise exr:halt-turing1937 {level=4 source=turing1937}
チューリングの論文のセクション 8 は、マシンが *サークルフリー* であるかどうか、つまり無限に多くの桁を出力するかどうかを決定するマシンは存在しないことを証明しています。議論を読んでください。停止するマシンではなく円のないマシンを使用する理由と、そこにある斜めのマシンが @thm:halt-halting の $D$ にどのように対応するかを説明してください。
:::

::: exercise exr:halt-rado1962 {level=4 source=rado1962}
Radó の論文は、$\Sigma$ が計算可能ではないことを証明しています。この弱い事実について簡単に証明してください。 $\Sigma$ が計算可能であると仮定し、$x \mapsto \Sigma(2x) + 1$ を計算する $C$ 状態を持つマシンを使用し、その前に @thm:halt-busy-beaver の $\mathrm{Wr}_x$ を置き、$x$ を適切に選択します。
:::

::: exercise exr:halt-compute {level=2 compute=true}
Go パッケージ `examples/F5/univ` を `examples` の `go test ./F5/univ` とともに使用するか、独自のプログラムを使用します。

1. $x, y \le 3$ の第 1 章の Mult の数で `Universal` を実行し、出力とラウンド数を直接実行のステップと比較します。
2. $20$ ステージの $P_{56}$ で `Dovetail` を実行します。どの入力がどの段階でリストされていますか?
3. `Smn` を使用して $s^1_1(e_{\mathrm{Mult}}, 3)$ をビルドし、$y \le 10$ の $3y$ を計算することを確認します。
:::

::: exercise exr:halt-lean {level=2 lean=true}
Lean with Mathlib で、`ComputablePred.halting_problem` から `¬ComputablePred fun c => (Nat.Partrec.Code.eval c 0).Dom` を証明します。次に、`ComputablePred.halting_problem_re` と `Nat.Partrec.Code.eval_part` のステートメントを読み、この章のどの結果が一致するかを言います。
:::

::: lean exr:halt-lean
:::
