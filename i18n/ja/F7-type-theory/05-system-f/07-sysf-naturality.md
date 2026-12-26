---
title: 「リンク：自然」
---

このセクションは F6 と接します。リストの自由定理を自然変換の二乗として解釈します。後の章はそれに依存しません。

## 自由定理と自然変換 {#sec:sysf-link-f6 link=F6}

F6 では、関手 $F$ はオブジェクトと射 (@def:fnt-functor) に作用し、自然変換 $\alpha \colon F \Rightarrow G$ は、すべての $f \colon X \to Y$ (@def:fnt-natural) に対する $G(f) \circ \alpha_X = \alpha_Y \circ F(f)$ を含む射のファミリー $\alpha_X \colon F(X) \to G(X)$ です。有限リストは関手 $\mathrm{List} \colon \mathsf{Set} \to \mathsf{Set}$ を与えます。これは、セット $S$ を $S$ の要素の有限リストのセットに送信し、関数 $f$ を各エントリに $f$ を適用する関数に送信します。すべてのセット $S$ で行われるリストの反転は、ファミリー $\mathrm{rev}_S$ であり、平方
$$ \mathrm{List}(f) \circ \mathrm{rev}_S = \mathrm{rev}_T \circ \mathrm{List}(f) \qquad (f \colon S \to T) $$
両方の側が $[s_1, \dots, s_n]$ を $[f(s_n), \dots, f(s_1)]$ に送信するため、成立します。したがって、$\mathrm{rev}$ は、$\mathrm{List}$ からそれ自体への自然な変換です。

@prop:sysf-map はシステム F 内の同じ正方形です。タイプ $\mathrm{List}\,B$ は $\mathrm{List}(S)$ の一部を果たし、項 $\mathrm{map}\,[B]\,[C]\,f$ は $\mathrm{List}(f)$ の一部を果たし、タイプ $\forall X.\mathrm{List}\,X \to \mathrm{List}\,X$ の項 $r$ のインスタンス $r\,[B]$ はコンポーネントの一部を果たします。この命題は、平方は結果の再構築に至るまですべての標準リスト上で交換され、@fig:sysf-free-theorem は $\mathrm{rev}$ に対してそれを描画します。集合との違いは、正方形がどこから来るかです。セットについては、ファミリーごとに手動でチェックしますが、関数 $\mathrm{List}(S) \to \mathrm{List}(S)$ の多くのファミリーは不自然です。数値のリストをソートし、他のリストを変更しないものは失敗します。システム F では、パラメトリック性により、型のすべての項の 2 乗が得られます。

@thm:sysf-reynolds では型にモデルがないため、システム F 全体の $\mathsf{Set}$ では正方形を読み取ることができません。 $\forall X.F(X) \to G(X)$ 型のすべての項が自然な変換を与える多態性のモデルは、他のカテゴリから構築されており、このボリュームを超えています。
